package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/huh"
)

// findFFmpeg looks for an ffmpeg built with libass, which draws the subtitles.
func findFFmpeg() (string, error) {
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		install := "brew install ffmpeg-full"
		if runtime.GOOS == "windows" {
			install = "winget install Gyan.FFmpeg"
		}
		return "", fmt.Errorf(m.noFFmpeg, install)
	}
	out, err := exec.Command(p, "-hide_banner", "-filters").Output()
	if err != nil {
		return "", fmt.Errorf("%s -filters: %w", p, err)
	}
	if !strings.Contains(string(out), " subtitles ") {
		hint := m.noLibass
		if runtime.GOOS == "darwin" {
			hint += " (brew install ffmpeg-full)"
		}
		return "", errors.New(hint)
	}
	return p, nil
}

// pickEncoder returns the first encoder that encodes a test frame: for "auto",
// qsv (Intel Quick Sync) and then x265. When none does, the error carries the
// last line ffmpeg printed.
func pickEncoder(ctx context.Context, ffmpeg, enc string) (string, error) {
	cands := []string{enc}
	if enc == "auto" {
		cands = []string{"qsv", "x265"}
	}
	var err error
	for _, e := range cands {
		args := append([]string{"-hide_banner", "-v", "error", "-f", "lavfi", "-i", "color=s=256x256", "-frames:v", "1"},
			encoderArgs(e, 18)...)
		out, runErr := exec.CommandContext(ctx, ffmpeg, append(args, "-f", "null", "-")...).CombinedOutput()
		if runErr == nil {
			return e, nil
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		err = fmt.Errorf(m.noEncoder, e, cmp.Or(strings.TrimSpace(lines[len(lines)-1]), runErr.Error()))
	}
	return "", err
}

// encoderArgs are the ffmpeg video options: HEVC 10 bit, which every TV that
// plays HEVC accepts and which bands less in gradients than 8 bit.
func encoderArgs(enc string, quality int) []string {
	q := strconv.Itoa(quality)
	if enc == "qsv" {
		return []string{"-c:v", "hevc_qsv", "-profile:v", "main10", "-pix_fmt", "p010le", "-preset", "slow", "-global_quality", q}
	}
	return []string{"-c:v", "libx265", "-preset", "medium", "-crf", q, "-pix_fmt", "yuv420p10le", "-x265-params", "log-level=error"}
}

// runFFmpegBurn runs ffmpeg with -progress on stdout and collects stderr lines.
func (t tools) runFFmpegBurn(ctx context.Context, dir string, args []string, frames int64, progress func(int)) ([]string, error) {
	cmd := exec.CommandContext(ctx, t.ffmpeg, args...)
	cmd.Dir = dir
	var errs []string
	out := &lineWriter{fn: func(l string) {
		v, ok := strings.CutPrefix(l, "frame=")
		if !ok || progress == nil || frames <= 0 {
			return
		}
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			progress(int(min(n*100/frames, 99)))
		}
	}}
	stderr := &lineWriter{fn: func(l string) { errs = append(errs, l) }}
	cmd.Stdout, cmd.Stderr = out, stderr
	err := cmd.Run()
	out.flush()
	stderr.flush()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg: %v: %s", err, strings.Join(errs[max(len(errs)-5, 0):], " | "))
	}
	if len(errs) > 5 {
		errs = append(errs[:5], fmt.Sprintf("ffmpeg: (+%d)", len(errs)-5))
	}
	return errs, nil
}

// burn draws <dir>/<sub> onto the first video track of src, with the fonts in
// <dir>/fonts, and writes only that video to dst. sub is an ASS/SSA or SRT file
// name relative to dir. It runs inside dir so the filter never sees the path of
// src: brackets, quotes and drive colons would need escaping there. -copyts
// keeps the original timestamps, which the subtitles are timed against. With
// progress and the number of frames, it reports the percentage done, counting
// frames: with -copyts the out_time of -progress lags, by seconds on a short
// file. The errors ffmpeg prints on a run that succeeds (a damaged frame, a
// missing glyph) are returned as warnings, at most 5.
func (t tools) burn(ctx context.Context, dir, src, sub, dst, enc string, quality int, frames int64, progress func(int)) ([]string, error) {
	args := []string{"-nostdin", "-hide_banner", "-v", "error", "-nostats", "-progress", "pipe:1", "-y",
		"-copyts", "-i", src, "-map", "0:v:0", "-map_metadata", "-1", "-map_chapters", "-1",
		"-vf", "subtitles=" + sub + ":fontsdir=fonts"}
	args = append(args, encoderArgs(enc, quality)...)
	args = append(args, "-f", "matroska", dst)
	return t.runFFmpegBurn(ctx, dir, args, frames, progress)
}

// burnOverlay composites an image subtitle stream (PGS/VobSub) onto the video
// with scale2ref+overlay. subIndex is ffmpeg's 0:s:N. dst is an absolute path.
func (t tools) burnOverlay(ctx context.Context, src string, subIndex int, dst, enc string, quality int, frames int64, progress func(int)) ([]string, error) {
	fc := fmt.Sprintf("[0:s:%d][0:v:0]scale2ref[sub][vid];[vid][sub]overlay=eof_action=pass[v]", subIndex)
	args := []string{"-nostdin", "-hide_banner", "-v", "error", "-nostats", "-progress", "pipe:1", "-y",
		"-copyts", "-i", src, "-filter_complex", fc, "-map", "[v]",
		"-map_metadata", "-1", "-map_chapters", "-1"}
	args = append(args, encoderArgs(enc, quality)...)
	args = append(args, "-f", "matroska", dst)
	return t.runFFmpegBurn(ctx, "", args, frames, progress)
}

// burnFile is process for --burn: pick the track, draw it onto the video and mux
// the audio back. cands are burnable text tracks (ASS/SSA or SRT).
func burnFile(ctx context.Context, t tools, c config, src, dst, tmp string, info mkvInfo, cands []track, r *result, live bool) result {
	fail := func(err error) result { return r.end(failed, "%v", err) }
	vi := slices.IndexFunc(info.Tracks, func(tr track) bool { return tr.Type == "video" })
	if vi < 0 {
		return r.end(skipped, "%s", m.noVideo)
	}
	tr, again, err := c.pick.pick(cands)
	if err != nil {
		return r.end(skipped, "%v", err)
	}
	note := ""
	if again {
		note = " " + m.sameAsBefore
	}
	r.logf(m.burnTrack, tr.ID, tr.lang(), describe(tr), note)
	if c.dryRun {
		return r.end(done, m.wouldWrite, relName(c.out, dst))
	}

	var progress func(int)
	if live {
		show("      " + m.burning)
		progress = func(p int) { show(fmt.Sprintf("      %s %d%%", m.burning, p)) }
	}
	// The encoded video goes to the temp folder, usually a fast internal disk,
	// and only the final mux writes to the output, often a USB drive.
	video := filepath.Join(tmp, "video.mkv")
	frames := frameCount(info, info.Tracks[vi])
	var warns []string
	if tr.isImageSub() {
		si := subtitleIndex(info.Tracks, tr.ID)
		if si < 0 {
			return fail(fmt.Errorf("subtitle stream for track %d", tr.ID))
		}
		warns, err = t.burnOverlay(ctx, src, si, video, c.encoder, c.quality, frames, progress)
	} else {
		if live {
			show("      " + m.extracting)
		}
		atts := info.Attachments
		if !tr.isASS() {
			atts = nil
		}
		warns, err = t.extract(ctx, src, tmp, []track{tr}, atts)
		if err != nil {
			return fail(err)
		}
		for _, w := range warns {
			r.warn(w)
		}
		if live {
			show("      " + m.burning)
		}
		warns, err = t.burn(ctx, tmp, src, tr.subFile(), video, c.encoder, c.quality, frames, progress)
	}
	if err != nil {
		return fail(err)
	}
	for _, w := range warns {
		r.warn(w)
	}
	if live {
		progress = func(p int) { show(fmt.Sprintf("      "+m.remuxing, p)) }
	}
	if err := writePart(r, dst, func(part string) ([]string, error) {
		return t.muxBurned(ctx, video, src, part, info.Tracks[vi], progress)
	}); err != nil {
		return fail(err)
	}
	return r.end(done, "%s", relName(c.out, dst))
}

// frameCount is the number of frames of the video track v: from mkvmerge's
// statistics tags, else from the container duration (which a longer track can
// stretch); 0 when unknown.
func frameCount(info mkvInfo, v track) int64 {
	if n, err := strconv.ParseInt(v.Properties.Frames, 10, 64); err == nil && n > 0 {
		return n
	}
	if d := v.Properties.FrameDur; d > 0 {
		return info.Container.Properties.Duration / d
	}
	return 0
}

// picker chooses the burnable track, the same way for every file of a batch.
type picker struct {
	lang string                      // --burn-lang
	ask  func([]track) (track, bool) // nil without a terminal to ask on
	mu   sync.Mutex
	last *track // the previous answer, matched by language and name
}

// pick returns the track to burn and whether it repeats the previous answer.
// Several candidates and no way to ask is an error: the file is skipped.
func (p *picker) pick(all []track) (track, bool, error) {
	cands := all
	if p.lang != "" {
		cands = slices.DeleteFunc(slices.Clone(all), func(tr track) bool { return !tr.hasLang(p.lang) })
		if len(cands) == 0 {
			return track{}, false, fmt.Errorf(m.noLangMatch, p.lang)
		}
	}
	if len(cands) == 1 {
		return cands[0], false, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last != nil {
		same := slices.DeleteFunc(slices.Clone(cands), func(tr track) bool {
			return tr.lang() != p.last.lang() || tr.Properties.Name != p.last.Properties.Name
		})
		if len(same) == 1 {
			return same[0], true, nil
		}
	}
	if p.ask == nil {
		if p.lang != "" {
			return track{}, false, errors.New(m.manyASS)
		}
		return track{}, false, errors.New(m.manyASS + m.useBurnLang)
	}
	tr, ok := p.ask(cands)
	if !ok {
		return track{}, false, errors.New(m.noAnswer)
	}
	p.last = &tr
	return tr, false, nil
}

// hasLang matches the ISO 639-2 code (spa) or the IETF tag (es, es-419) of the
// track: "es" also takes "es-419".
func (t track) hasLang(l string) bool {
	p := t.Properties
	return strings.EqualFold(p.Language, l) || strings.EqualFold(p.LanguageIETF, l) ||
		len(p.LanguageIETF) > len(l) && strings.EqualFold(p.LanguageIETF[:len(l)+1], l+"-")
}

// stdinLines reads stdin once for the whole run, in the background. Only start
// it for the numbered fallback: a concurrent Scanner on os.Stdin steals key
// events from the TUI (huh/bubbletea), so arrows/Enter appear dead on Windows
// and other terminals.
var stdinLines = sync.OnceValue(func() <-chan string { return readLines(os.Stdin) })

// readLines sends each line of r, closing the channel at the end of the input.
// Reading in a goroutine lets askTrackNumber give up on Ctrl+C: on Linux and
// macOS a blocked read survives the signal, which signal.NotifyContext catches.
func readLines(r io.Reader) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		s := bufio.NewScanner(r)
		for s.Scan() {
			ch <- s.Text()
		}
	}()
	return ch
}

// trackOptionLabel is one line in the burn track picker (TUI or numbered).
func trackOptionLabel(tr track) string {
	return fmt.Sprintf("%s %d  %-16s %s%s", m.track, tr.ID, tr.Properties.CodecID, tr.lang(), describe(tr))
}

// Hooks for tests: the real TUI and the lazy stdin reader. Production code
// leaves these as the defaults below.
var (
	runTrackTUI     = askTrackTUI
	startStdinLines = func() <-chan string { return stdinLines() }
)

// askTrack prefers an arrow-key TUI; if raw mode is unavailable it falls back to
// numbered input. Esc/Ctrl+C or end of input means no answer.
// The numbered stdin reader must not start before the TUI (see stdinLines).
func askTrack(ctx context.Context, cands []track) (track, bool) {
	if tr, ok, used := runTrackTUI(ctx, cands); used {
		return tr, ok
	}
	return askTrackNumber(ctx, startStdinLines(), cands)
}

func askTrackTUI(ctx context.Context, cands []track) (track, bool, bool) {
	var idx int
	opts := make([]huh.Option[int], len(cands))
	for i, tr := range cands {
		opts[i] = huh.NewOption(trackOptionLabel(tr), i)
	}
	km := huh.NewDefaultKeyMap()
	km.Quit = key.NewBinding(key.WithKeys("ctrl+c", "esc"), key.WithHelp("esc", "cancel"))
	sel := huh.NewSelect[int]().Title(m.askTrack).Options(opts...).Value(&idx)
	if len(cands) > 12 {
		sel = sel.Height(12)
	}
	form := huh.NewForm(huh.NewGroup(sel)).WithKeyMap(km)
	if !color {
		form = form.WithTheme(huh.ThemeBase())
	}
	err := form.RunWithContext(ctx)
	if err == nil {
		return cands[idx], true, true
	}
	if errors.Is(err, huh.ErrUserAborted) || errors.Is(err, context.Canceled) {
		return track{}, false, true
	}
	return track{}, false, false
}

// askTrackNumber lists the candidates and reads numbers until one is valid.
func askTrackNumber(ctx context.Context, lines <-chan string, cands []track) (track, bool) {
	fmt.Println("      " + m.askTrack)
	for i, tr := range cands {
		fmt.Printf("        %d) %s\n", i+1, trackOptionLabel(tr))
	}
	for {
		fmt.Print("      " + m.askNumber)
		select {
		case l, ok := <-lines:
			if !ok {
				fmt.Println()
				return track{}, false
			}
			if n, err := strconv.Atoi(strings.TrimSpace(l)); err == nil && n >= 1 && n <= len(cands) {
				return cands[n-1], true
			}
		case <-ctx.Done():
			fmt.Println()
			return track{}, false
		}
	}
}
