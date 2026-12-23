## Releasing dex

### Version Management

Version comes from git tags via `git describe`. No manual editing needed.

### Workflow

```bash
# make changes, commit
git add .
git commit -m "description of changes"

# tag the release
git tag v0.3.3

# push to odin and github
git push origin master --tags
git push github master --tags

# build all platforms into dist/, with a local copy in releases/
make release
```
Then create a GitHub release for the tag and upload the files in `dist/`.
Binaries never go in Git.

### What `git describe` produces

```
v0.3.0                    # exactly on tag
v0.3.0-3-g1a2b3c4         # 3 commits after tag
v0.3.0-3-g1a2b3c4-dirty   # uncommitted changes present
```

### Quick check

```bash
./dex -v
```
