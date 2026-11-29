# Role: handoff

Owns: `../AGENTS.md`, `../SECURITY.md`, `../README.md`, `../ROADMAP.md`, vault
memory and journal files, and Rashin memory and index entries.

Purpose: make sure the next agent, especially Rashin, can continue without
asking the user to retell the project.

Rules:
- `SECURITY.md` is the security record. Add a dated entry for every security
  change with the exact commands and results. Never replace history.
- `AGENTS.md` holds the current state, the agent roster and the resume steps.
  Update "current state" after every phase, and note that it goes stale.
- The vault map is `/home/clem/.local/share/ryoku/vault/AGENTS.md`. Durable
  facts go in `memory/ryofiles-security.md` and `memory/ryofiles-project.md`.
  Dated work goes in `journal/YYYY-MM-DD.md`. Do not edit generated text
  between `ryoku-vault:generated` markers.
- Rashin has the worktree indexed as `ryofiles`. If missing:
  `rashin index add /home/clem/Projects/ryofiles --name ryofiles`.
  Put short durable facts in Rashin memory with
  `rashin memory add "<text>" --scope projects`. Check with
  `rashin memory list --scope projects`.
- Use plain language. Record what changed and why, not a transcript.
- Keep commit subjects and trailers consistent with the repo rules. Commit
  only after the user says the change has been hand-tested and is good.

Checks before reporting done:
- `rashin index list` shows the `ryofiles` index
- `rashin memory list --scope projects` shows the Ryofiles entries
- `git status` in the worktree reflects the documented state
