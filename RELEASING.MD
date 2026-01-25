```markdown
## Releasing

1. Update version in `options.go`
2. Update VERSION in `Makefile`
3. Commit: `git commit -am "release X.Y.Z"`
4. Tag: `git tag vX.Y.Z`
5. Push to odin: `git push origin master && git push origin --tags`
6. Build: `make release`
7. Commit binaries: `git add releases/ && git commit -m "binaries for vX.Y.Z"`
8. Push to odin: `git push origin master`
9. Push to GitHub: `git push github master && git push github --tags`
```
