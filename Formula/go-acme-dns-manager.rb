# Homebrew formula for go-acme-dns-manager. This repository is its own tap.
#
# The release build rewrites the version line, the four sha256 lines by their
# marker comments and the bottle block between the BOTTLE markers. Keep the
# markers, and keep each url line directly above its sha256 line.
class GoAcmeDnsManager < Formula
  desc "Obtain and renew ACME certificates with DNS-01 challenges through acme-dns"
  homepage "https://github.com/oetiker/go-acme-dns-manager"
  version "0.10.0"
  license "MIT"

  # BOTTLE-START
  bottle do
    root_url "https://github.com/oetiker/go-acme-dns-manager/releases/download/v0.10.0"
    sha256 cellar: :any_skip_relocation, arm64_ventura: "e169f4739de9adcca27a2a97bead337dc387f993b5a822ba2aa7d1895d8e6fa2"
  end
  # BOTTLE-END

  on_macos do
    on_arm do
      url "https://github.com/oetiker/go-acme-dns-manager/releases/download/v#{version}/go-acme-dns-manager-#{version}-aarch64-apple-darwin.tar.gz"
      sha256 "b8a7c83aad9200ab660b58c8c99a46ece48c8d1474d3b5b41d8881a7fa1840e2" # mac-arm
    end
    on_intel do
      url "https://github.com/oetiker/go-acme-dns-manager/releases/download/v#{version}/go-acme-dns-manager-#{version}-x86_64-apple-darwin.tar.gz"
      sha256 "165a7f485020d4cfc7d7b566fe92d17c4c89c415ddbc041e5d36e9c01cb7ebea" # mac-x86
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/oetiker/go-acme-dns-manager/releases/download/v#{version}/go-acme-dns-manager-#{version}-x86_64-unknown-linux-musl.tar.gz"
      sha256 "a3f303fa8684be24b2e40766714a829c5f7aad5bd30df32deaa6ea011f1a5dc6" # linux-x86
    end
    on_arm do
      url "https://github.com/oetiker/go-acme-dns-manager/releases/download/v#{version}/go-acme-dns-manager-#{version}-aarch64-unknown-linux-musl.tar.gz"
      sha256 "e00f007ffe98431ef48efe872189b908baecda5c219cb64e2ac9d7401010a8ea" # linux-arm
    end
  end

  def install
    bin.install "go-acme-dns-manager"
    Dir["man/*.[1-9]"].each { |page| (man/"man#{page[-1]}").install page }
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/go-acme-dns-manager -version")
  end
end
