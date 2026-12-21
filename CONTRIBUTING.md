# Contributing to protobuf

Thanks for helping! protobuf is BinX's Protocol Buffers wire format; `binx protoc`, in the compiler, writes the code for .proto files that uses it.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the smallest example, `binx --version`, your system). Search the issues first; it may already be there. A security problem goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/protobuf/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. A change to what is written must still match Google's protoc byte for byte (`testdata/make.sh` writes the files the tests compare with). Format with `binx fmt`, and say what changed in the README.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
