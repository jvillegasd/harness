# Foreign targets

Every target other than the current task branch is foreign. A foreign review creates no refs of its own (a fetch by pull request lands only in `FETCH_HEAD`), commits nothing, pushes nothing, and fixes nothing: it skips Fix, and its confirmed findings stay `confirmed` in its verdict, for the owner to route through `address-review` on the owning branch.

When a foreign `<sha>` is not what this checkout has checked out, the reader reads it from one read worktree: `harness review worktree add --branch <key> <sha>` prints its path. It is the only worktree this review creates, the main session's reproduction runs reuse it, and Verify's last step retires it, so it lives for one run; a run that dies leaves its record, which keeps `harness review remove` and `harness review prune` off that directory until it is retired. Reproduction files written there are saved with it as a patch when it is retired.
