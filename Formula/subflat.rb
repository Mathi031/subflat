# Template for Formula/subflat.rb. Render with:
#   scripts/homebrew/render.sh <version> <checksums.txt>
# Publish the result to Mathi031/homebrew-tap as Formula/subflat.rb.
class Subflat < Formula
  desc "Flatten ASS/SSA MKV subtitles to SRT, or burn ASS/SRT/PGS onto the video"
  homepage "https://github.com/Mathi031/subflat"
  license "MIT"
  version "1.3.1"

  on_macos do
    on_arm do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.1/subflat-darwin-arm64"
      sha256 "80b762fd1e33b866346ab1a0f4ebc62f800eb95463ffd2b6cfe5af274f42a545"
    end
    on_intel do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.1/subflat-darwin-amd64"
      sha256 "315917b23af4c6fedd8ad898b84647d8708832aa936d98910311baf630509404"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.1/subflat-linux-arm64"
      sha256 "5f794126aa9b8c557a5dee1a6d804e7c1ea37b29a1789385f8e821a5ef856af6"
    end
    on_intel do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.1/subflat-linux-amd64"
      sha256 "77560c854b16193d4a79a5997b32544198652d79db5964d5b135c68ac69bbfc6"
    end
  end

  def install
    bin.install Dir["subflat-*"].first => "subflat"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/subflat --version")
  end
end
