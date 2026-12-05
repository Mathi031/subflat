# Homebrew formula

After a `v*` GitHub Release that includes Linux binaries and `checksums.txt`:

```sh
gh release download v1.3.0 -p checksums.txt -D /tmp/subflat-rel
scripts/homebrew/render.sh 1.3.0 /tmp/subflat-rel/checksums.txt > Formula/subflat.rb
```

Publish to the tap (repo [`Mathi031/homebrew-tap`](https://github.com/Mathi031/homebrew-tap)):

```sh
# once: create the tap if it does not exist
gh repo create Mathi031/homebrew-tap --public --description "Homebrew tap for Mathi031 tools"

git clone git@github.com:Mathi031/homebrew-tap.git /tmp/homebrew-tap
mkdir -p /tmp/homebrew-tap/Formula
cp Formula/subflat.rb /tmp/homebrew-tap/Formula/
cd /tmp/homebrew-tap && git add Formula/subflat.rb && git commit -m "formula: subflat 1.3.0" && git push
```

Then:

```sh
brew install Mathi031/tap/subflat
```

Until the tap has a formula, use `scripts/install.sh` / `scripts/install.ps1` or a release binary.
