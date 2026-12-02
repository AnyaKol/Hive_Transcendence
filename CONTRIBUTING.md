# Contributing Guide

How our team works on this repository. **This is a draft proposal**: discuss it at the next team meeting, change whatever the team disagrees with, then remove this line.

Evaluators look at the git history, so following this guide also helps us meet the subject's requirements: commits from every member, clear messages, fair distribution of work.

---

## 1. Golden rules

1. **Never push directly to `main`.** All changes go through a pull request (PR).
2. **`main` must always run.** `git clone` + `.env` + the single start command must work at any commit on `main`.
3. **No secrets in git.** Never commit `.env`, API keys, certificates or passwords. Only `.env.example`, with dummy values.
4. **Commit as yourself.** Every member's commits must show up under their own name, so nobody commits someone else's work for them.
5. **Understand what you merge.** Anyone may be asked to explain or change any part of the code during evaluation, including AI-assisted code.
6. **Keep the browser console clean.** A PR that adds a console warning or error is not finished.

## 2. Setup

```bash
git clone git@github.com:AnyaKol/Hive_Transcendence.git
cd Hive_Transcendence
cp .env.example .env    # then fill in the values
# start command: TBD (see README → Instructions)
```

Make sure your git identity matches your GitHub account, so your commits are credited to you:

```bash
git config user.name  "Your Name"
git config user.email "the-email-on-your-github-account"
```

## 3. Branches

Create a branch from an up-to-date `main` for every task:

```bash
git switch main
git pull
git switch -c <type>/<short-description>
```

| Type | Use for | Example |
|---|---|---|
| `feat/` | New feature or module | `feat/friends-system` |
| `fix/` | Bug fix | `fix/login-validation` |
| `docs/` | Documentation only | `docs/readme-db-schema` |
| `refactor/` | Code change with no behaviour change | `refactor/auth-service` |
| `chore/` | Tooling, Docker, CI, dependencies | `chore/nginx-tls` |
| `test/` | Adding or fixing tests | `test/auth-endpoints` |

Keep branches **short-lived** (a few days at most) and focused on one task. Delete them after merging.

## 4. Commit messages

We follow a simplified [Conventional Commits](https://www.conventionalcommits.org/) format:

```
<type>(<scope>): <what changed, imperative, lower case, no full stop>

<optional body: why the change was made, anything non-obvious>
```

- **type**: `feat`, `fix`, `docs`, `refactor`, `chore`, `test`, `style`
- **scope** (optional): the part of the app affected, e.g. `auth`, `chat`, `db`, `frontend`, `docker`

Good:

```
feat(auth): add email and password sign-up endpoint
fix(chat): prevent duplicate messages after reconnect
docs(readme): describe database schema
chore(docker): generate self-signed TLS certificate at startup
```

Bad:

```
update
fix stuff
WIP
asdf
final version 2
```

Small, frequent commits are better than one giant commit at the end. Each commit should do one thing.

## 5. Pull requests

1. Push your branch: `git push -u origin <branch-name>`
2. Open a PR into `main` on GitHub.
3. Fill in the PR description:
   - **What** changed and **why**
   - **How to test** it (steps a reviewer can follow)
   - Linked issue (e.g. `Closes #12`)
   - Screenshots for UI changes
4. Request a review from **at least one** teammate (the Tech Lead for critical parts: auth, security, database schema, infrastructure).
5. Address review comments with new commits.
6. Once approved and up to date with `main`, merge with **Squash and merge** or **Rebase and merge** (team to choose one), then delete the branch.

### Before opening a PR

- [ ] The project still starts with the single start command
- [ ] My feature works end to end in the latest Chrome
- [ ] The browser console shows no warnings or errors
- [ ] New inputs are validated on **both** frontend and backend
- [ ] No secrets, `.env` files, debug logs or commented-out code are included
- [ ] New environment variables are added to `.env.example`
- [ ] Database changes include a migration, and the README schema is updated if needed
- [ ] The README is updated if I added a feature or module (Features List / Modules / Individual Contributions)

## 6. Code review

Reviewers check:

- **Does it work?** Pull the branch and try it, don't just read the diff.
- **Is it understandable?** If you can't explain it, ask. The author must be able to explain it at evaluation too.
- **Security:** input validation, authentication and authorisation checks, no secrets, no SQL injection or XSS.
- **Multi-user safety:** what happens if two users do this at the same time?
- **Requirements:** does it break anything in [`docs/REQUIREMENTS_CHECKLIST.md`](docs/REQUIREMENTS_CHECKLIST.md)?

Be kind and specific. Suggest, don't demand. Review within **24–48 hours** so nobody is blocked.

## 7. Task tracking

- Every piece of work has an **issue** on the board (tool: TBD, e.g. GitHub Projects).
- Assign yourself before starting, so two people don't do the same task.
- Move the card as you go: **Backlog → To do → In progress → In review → Done**.
- Reference the issue in your PR (`Closes #<number>`).

## 8. Communication

- **Channel:** FT_TRANSCENDENCE (Discord)
- **Weekly sync:** TBD (day/time). Each member covers what they did, what's next, and what's blocking them.
- Say early when you're stuck or won't finish something in time; the PM can rebalance work.
- Important decisions (stack, modules, schema) are written down in `docs/` so everyone can find them later.

## 9. Using AI tools

The subject allows AI, but **you are responsible for every line you commit**.

- Only commit AI-generated code you fully understand and can modify yourself.
- Review, test and question AI output like any other code.
- Note significant AI use in the README **Resources → AI usage** section (which tasks, which parts).
