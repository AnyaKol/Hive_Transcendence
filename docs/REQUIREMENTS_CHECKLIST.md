# Requirements Checklist

Based on the ft_transcendence subject, **version 19.0**. Re-check against the official subject before evaluation.

Anything in sections 1–4 that is not ticked **means the project is rejected**. Go through this list together as a team before booking an evaluation.

Legend: `[ ]` not done · `[x]` done and verified

---

## 1. General requirements (rejection if missing)

- [ ] The project is a **web application** with a **frontend**, a **backend** and a **database**
- [ ] Git is used with **clear, meaningful commit messages**
- [ ] The repository shows **commits from every team member**
- [ ] The commit history shows **fair work distribution** across the team
- [ ] Deployment uses a **containerisation solution** (Docker, Podman or equivalent)
- [ ] The whole project starts with **a single command**
- [ ] Works in the **latest stable Google Chrome**
- [ ] **No warnings or errors in the browser console** on any page or user flow
  - [ ] Checked with DevTools open on: landing, sign-up, login, every main page, logout
  - [ ] Checked with two users logged in at once
  - [ ] Checked after a backend restart or WebSocket disconnect

## 2. Privacy Policy and Terms of Service (rejection if missing)

- [ ] A **Privacy Policy** page exists
- [ ] A **Terms of Service** page exists
- [ ] Both are **easy to reach** from the app (e.g. footer links on every page)
- [ ] Both have **content relevant to this project**: real data collected, cookies, third parties (OAuth, AI APIs…), user rights
- [ ] Neither is a placeholder, lorem ipsum or an empty page

## 3. Multi-user support (rejection if missing)

- [ ] Several users can be **logged in and active at the same time**
- [ ] **Concurrent actions** by different users are handled correctly
- [ ] **Real-time updates** reach all connected users where applicable
- [ ] **No data corruption or race conditions** when users act at the same time
  - [ ] Tested by having two browsers or profiles do the same action at once

## 4. Technical requirements (rejection if missing)

- [ ] The frontend is **clear, responsive and accessible** on all device sizes
  - [ ] Checked on phone, tablet and desktop widths
- [ ] Uses a **CSS framework or styling solution** (Tailwind, Bootstrap, MUI…)
- [ ] Credentials are in a **local `.env` file that git ignores**
- [ ] An **`.env.example`** file is committed
- [ ] No secrets in git history (`git log -p | grep -i -E "password|secret|api_key"` is clean)
- [ ] The database has a **clear schema** and **well-defined relations**
- [ ] **Sign-up and login with email and password**
- [ ] Passwords are **hashed and salted** (bcrypt / argon2), never stored in plain text
- [ ] **All forms and user inputs are validated on the frontend**
- [ ] **All forms and user inputs are validated on the backend** (tested by bypassing the UI, e.g. with curl)
- [ ] **HTTPS is used everywhere** on the backend (API and WebSockets: `wss://`)
  - [ ] Plain HTTP redirects to HTTPS or is refused

## 5. Team organisation

- [ ] The required roles are assigned: **Product Owner**, **Project Manager / Scrum Master**, **Tech Lead / Architect**, **Developers**
- [ ] Every member can explain **how roles were distributed**
- [ ] Every member can explain **how work was organised and divided**
- [ ] Every member can explain **how the team communicated**
- [ ] Every member can explain **their own contribution**
- [ ] Every member understands the codebase well enough to make a **small live change** during evaluation, including any AI-assisted parts

## 6. README.md

- [ ] The **first line** is in italics and reads exactly: *This project has been created as part of the 42 curriculum by &lt;login1&gt;, &lt;login2&gt;, …*
- [ ] **Description**: project name, goal, overview, key features
- [ ] **Instructions**: prerequisites (software, versions, `.env` setup) and step-by-step run instructions
- [ ] **Resources**: references, plus **how AI was used** (which tasks, which parts)
- [ ] **Team Information**: role(s) and responsibilities for every member
- [ ] **Project Management**: work organisation, tools, communication channels
- [ ] **Technical Stack**: frontend, backend, database (and why), other key libraries, justification
- [ ] **Database Schema**: diagram or description, relations, key fields and types
- [ ] **Features List**: every feature, who built it, what it does
- [ ] **Modules**: every module, point calculation, justification, implementation, who worked on it
- [ ] **Individual Contributions**: per member, including challenges and how they were overcome
- [ ] The README is clear, complete, professional and honest

## 7. Modules (minimum 14 points)

Major = 2 points · Minor = 1 point. **Only fully working modules count.** Aim for 16–18 points as a buffer.

| Module | Type | Pts | Owner | Works end to end | Demo prepared |
|---|---|---|---|---|---|
| TBD | | | | [ ] | [ ] |
| **Total** | | **0** | | | |

### Module dependencies

- [ ] Gaming modules (AI opponent, tournament, customisation, spectator, multiplayer 3+, second game) → **a working game exists first**
- [ ] Game statistics & match history → **a working game exists first**
- [ ] Advanced chat → **the basic chat from "User interaction" exists first**
- [ ] SSR and the ICP blockchain backend are **not both claimed**
- [ ] Every custom "Module of choice" has a full justification in the README

## 8. Final pre-evaluation run

Do this on a **fresh clone** on a machine that has never run the project:

- [ ] `git clone` → `cp .env.example .env` → fill in values → **single start command** works
- [ ] No manual steps were needed apart from the `.env` setup described in the README
- [ ] The HTTPS certificate is generated or provided automatically
- [ ] The full user journey works in Chrome with **DevTools console open and empty**
- [ ] Two users in two browsers can interact at the same time
- [ ] Privacy Policy and ToS are reachable from the footer
- [ ] Every claimed module has been demoed once by its owner
