# Contributing

sitrep is one Go program. `make build` builds `./sitrep`, and `make test` is the one check, which CI also runs on Linux and macOS: `gofmt`, `go mod tidy -diff`, `go vet` and `go test -race`.

The tests use a throwaway `$HOME` and a stub `claude`, so they never touch real settings or the API. The scenario tests run the built program through commands and hook events and compare with golden files (`go test ./internal/cli -update-golden` rewrites them). They began as comparisons with the last shell version, the git tag `bash-final`, which nothing uses now. `docs/GO-PORT.md` describes the port from shell to Go.

The rules the code keeps (untrusted text, owner-only files, hooks that never fail, and the rest) are in [AGENTS.md](AGENTS.md): read them before a change. Add a test for every behavior or bug fix. The pictures of the README are made by `make screenshots` (see [docs/THEMES.md](docs/THEMES.md)).

## Adding a language

The words of the dashboard, the `?` help, the color tool and the detail view are in `internal/i18n/lang/`, one JSON file for each language: `en.json` is the source (American spelling), `en-GB.json` holds only the texts that British spelling changes (colour, grey, summarised), `zh-Hans.json` is Simplified Chinese, `ja.json` is Japanese, `ko.json` Korean, `de.json` German, `es.json` Spanish, `fr.json` French, `pt-BR.json` Brazilian Portuguese, `ru.json` Russian and `uk.json` Ukrainian (the last eight machine-made, not yet read by a native speaker). A key that a language lacks shows the English text, so a language can be added in parts. A regional form of English is an overlay like `en-GB.json`: only the keys whose text differs, listed in `Overlay` in `internal/i18n/i18n.go`, with a test that fails for a key that is the same as English.

1. Copy `en.json` to `lang/<tag>.json` (a tag such as `it`, `pl` or `pt-PT`), and translate the values. Keep the keys, and keep every `{placeholder}` as it is. A key that depends on a count can be one text, or an object with the texts of the plural categories of the language (`zero`, `one`, `two`, `few`, `many`, `other`), which must have `other`. The keys of a keyboard (`gg`, `ctrl+d`, `x`) are typed as they are and are not translated.
2. Add the tag to `Shipped` in `internal/i18n/i18n.go`, say which locale values choose it in `fromLocale`, and say how many plural categories it has in `category`. `SITREP_LANG`, then `LC_ALL`, `LC_MESSAGES` and `LANG`, choose the language by its language part, and anything that is not shipped is English.
3. Run `go test ./internal/i18n ./internal/tui`. They check that every key of English is there, with the same placeholders, that no text holds a control or format character, and that the dashboard, the help, the color tool and the detail view draw at several widths without a key showing and without a line wider than the screen. A language whose words are longer than the English may need a shorter text for a key: the layout cuts a hint that does not fit, and never a character.
4. Write the review table: `docs/I18N-ZH.md` is the model, with the English beside the translation and where each text appears, so that a native reader can correct it without reading code. A catalog that nobody can read is not worth shipping.

`docs/I18N.md` is the plan and the reasons.

