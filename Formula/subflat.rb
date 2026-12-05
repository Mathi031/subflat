# Template for Formula/subflat.rb. Render with:
#   scripts/homebrew/render.sh <version> <checksums.txt>
# Publish the result to Mathi031/homebrew-tap as Formula/subflat.rb.
class Subflat < Formula
  desc "Flatten ASS/SSA MKV subtitles to SRT, or burn ASS/SRT/PGS onto the video"
  homepage "https://github.com/Mathi031/subflat"
  license "MIT"
  version "1.3.0"

  on_macos do
    on_arm do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.0/subflat-darwin-arm64"
      sha256 "1fd382be2c8d3cc852f336a774f1ca61b38de7fe3a9865b9937fdd4392573b99"
    end
    on_intel do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.0/subflat-darwin-amd64"
      sha256 "e6f80140276dc236113451c1c286cfb9c10efadd4d37a85db8de4d4c19baa09d"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.0/subflat-linux-arm64"
      sha256 "ae6560f14a781cd722d203e6e6e40ba5c24660a89ccb4853062302b4f9194c1b"
    end
    on_intel do
      url "https://github.com/Mathi031/subflat/releases/download/v1.3.0/subflat-linux-amd64"
      sha256 "2065aab4021eb24572c71754e633ae1bce420f3e2631b4f4c6d34a72284fae74"
    end
  end

  def install
    bin.install Dir["subflat-*"].first => "subflat"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/subflat --version")
  end
end
