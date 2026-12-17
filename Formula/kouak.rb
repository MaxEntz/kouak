# Head-only until the first release: install with `brew install --HEAD kouak`.
# Pushing a tag vX.Y.Z makes .github/workflows/release.yml regenerate this
# file with a stable url + sha256 (scripts/update-formula.sh).
class Kouak < Formula
  desc "Élève tes kouaks depuis ton terminal"
  homepage "https://github.com/MaxEntz/kouak"
  head "https://github.com/MaxEntz/kouak.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = "-s -w -X main.Version=HEAD"
    system "go", "build", *std_go_args(ldflags: ldflags), "./cmd/kouak"
  end

  def caveats
    <<~EOS
      Choisis ton serveur (une IP suffit) puis lance le jeu :
        kouak server <ip>
        kouak
    EOS
  end

  test do
    assert_match "kouak", shell_output("#{bin}/kouak version")
  end
end
