## Releasing dex

### Version Management

Version comes from git tags via `git describe`. No manual editing needed.

### Workflow

```bash
# make changes, commit
git add .
git commit -m "description of changes"

# tag the release
git tag v0.3.0

# build all platforms
make dist

# copy to releases
make release

# push to odin
git push origin master --tags

# push to github
git push github master --tags
```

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
```

Or if you want to push to both in one shot, you can add to your Makefile:

```makefile
push:
	git push origin master --tags
	git push github master --tags
```

Then `make release push` does everything.
