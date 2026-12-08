# Terminal app

Build from the repository root with Go 1.25 or later:

```sh
make
./krillion
```

On Windows without Make:

```powershell
go build -o krillion.exe .
.\krillion.exe
```

Use `↑`/`↓` or `j`/`k` to choose a round, `←`/`→` to move through the answers (rarest first), `c` to copy the selected answer, `a` to copy the top 10 for every round, and `r` to refresh. Press `q` to quit.

For scripts, run `./krillion --plain` or `./krillion --json`. Use `./krillion --demo` for an offline preview. `make release` builds all supported binaries in `dist/`.
