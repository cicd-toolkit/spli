# Homebrew formula of spli. This repository is its own tap:
#
#   brew tap cicd-toolkit/spli https://github.com/cicd-toolkit/spli
#   brew trust cicd-toolkit/spli    # Homebrew 7 and later
#   brew install spli
#
# The tag below is the released version. Raise it in the pull request that
# makes a release, together with CHANGELOG.md: .github/scripts/validate.sh
# fails the pull request when the two disagree. The tag itself is created by
# the release, minutes after that pull request is merged.
class Spli < Formula
  desc "Command-line tool for Splunk, Splunkbase and AppInspect"
  homepage "https://github.com/cicd-toolkit/spli"
  url "https://github.com/cicd-toolkit/spli.git", tag: "2.4.0"
  license "WTFPL"
  head "https://github.com/cicd-toolkit/spli.git", branch: "master"

  depends_on "go" => :build

  def install
    ldflags = "-X main.version=#{version} -X main.commit=#{Utils.git_head}"
    system "go", "build", *std_go_args(ldflags:)
    generate_completions_from_executable(bin/"spli", "completion")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/spli version")
    assert_match "splunkbase", shell_output("#{bin}/spli --help")
  end
end
