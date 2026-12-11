# AGENTS

## After finishing code changes

Whenever you finish writing or modifying code in this repo, push the current branch to **both** remotes before ending the turn:

1. `github` → `https://github.com/LlcGo/mouse.git`
2. `gitte` → `https://gitee.com/k71625/mouse.git`

### Push procedure (per remote)

For each remote, run:

```powershell
git push <remote> HEAD
```

**Retry rule:** if a push fails, wait **3 seconds**, then push again. Repeat until the push succeeds, or until **3 attempts** total have failed.

Completion criterion for this step: both remotes show a successful push in this turn, or each remote has exhausted 3 failed attempts (then report which remotes failed and the last error).

### Order

1. Commit only when the user asked for a commit (or changes are already committed and ready to push).
2. Push `github`, with retries as above.
3. Push `gitte`, with retries as above.
4. Report push results for both remotes.
