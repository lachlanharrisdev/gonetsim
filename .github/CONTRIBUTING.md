# Contributing

First off, thank you for considering contributing to GoNetSim. The open-source community is built on collaboration and it's people like you who contribute to the betterment of open-source security.

Following these guidelines helps to communicate that you respect the time of the developers managing and developing this open source project. In return, they should reciprocate that respect in addressing your issue, assessing changes, and helping you finalize your pull requests.

### Accepted Contributions

Most types of contributions are accepted and welcomed into GoNetSim, primarily as this is a non-affiliated project. We welcome anything from small improvements to documentation, writing tutorials or articles about our work, bug triaging and fixing, or any small-medium features.
We especially want new contributors to focus on existing issues that have been triaged and are open, as this will help divert the main developers' resources to larger, more strategic improvements.

### Potentially Unaccepted Contributions

GoNetSim fills a very specific role, and as such many new features may either be unnecessary or need to be made in the right way to exist in the way it does. As such, it may be common for feature requests to be denied. If your request is denied, its most likely because it doesn't fully align with GoNetSim's vision.

GoNetSim also has a strict AI usage policy. For more information please see [AI_USAGE.md](https://github.com/lachlanharrisdev/gonetsim/blob/main/.github/AI_USAGE.md)

Additionally, GoNetSim places strong emphasis on code quality and efficiency. If PRs or contributions are expected to be made exclusively with automated tooling or seem to have little care put into them, they may be denied.

# Rules

As a contributor to this repository, you must uphold key responsibilities. This ensures a safe space to collaborate and communicate with other contributors, and upholds the quality of GoNetSim.

**Responsibilities**
 * Ensure cross-device compatibility for every change that's accepted. Ensure changes aren't distro-specific and work across Linux, macOS and Windows
 * Create issues for any major changes and enhancements that you wish to make. Discuss things transparently and get community feedback.
 * Closely refer to developer documentation and guidelines. The whole process for PRs and contribution is outlined if you put just a little effort into finding information.
 * Remember that everyone is here to contribute and learn, we're all human and should be treated equally

# Your First Contribution

New to this repository or open source in general? Welcome to GoNetSim.

There are usually many [issues](https://github.com/lachlanharrisdev/gonetsim/issues), some smaller than others, which are open for anyone to fix. Issues aren't limited to "problems" in the code, but can also be feature improvements or general suggestions.

### First time in open source?

Don't worry! Here are some resources to help you get started. You can also always ask a contributor for advice or help.

* http://makeapullrequest.com/
* http://www.firsttimersonly.com/
* https://egghead.io/series/how-to-contribute-to-an-open-source-project-on-github

# Development

## Getting set up

GoNetSim is a single Go module with no code generation. A working Go toolchain (see `go.mod` for the required version) is all you need:

```sh
make build   # go build ./...
make test    # go test -race ./...
make lint    # golangci-lint run
make fmt     # gofmt -w .
```

`golangci-lint` must be installed separately.

## Running it locally

```sh
go run ./cmd/gonetsim handlers/irc.lua@:6667
```

The `handlers/` directory holds example Lua handlers and `docs/` holds the user-facing documentation. User documentation is browsable offline with `go run ./cmd/gonetsim docs`.

## Additional Notes

- **Commit messages** follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `chore:`, `docs:`); the release changelog groups them automatically.
