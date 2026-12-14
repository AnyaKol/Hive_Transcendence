*This project has been created as part of the 42 curriculum by &lt;login1&gt;, &lt;login2&gt;, &lt;login3&gt;, &lt;login4&gt;[, &lt;login5&gt;].*

# Hive_Transcendence

<!-- TODO: replace with the final project name once the idea is chosen -->

## Description

<!-- Clear project name, its goal and a brief overview. -->

**Project name:** TBD

**Goal:** a shared household planner that helps people living together (flatmates, families, couples) organise their home in one place.

**Overview:** users create or join a household and share its chores, shopping lists, expenses and calendar. Changes made by one member are shown to the other members in real time.

### Key features

<!-- Planned features; the final list depends on the chosen modules. -->

- Households with members (create, invite, join)
- Chores, including recurring ones, assigned to members
- Shared shopping lists
- Shared expenses split between members
- Household calendar

## Instructions

### Prerequisites

<!-- All needed software, tools and versions. -->

- Docker (tested with 29.9) with the Docker Compose v2 plugin (`docker compose`, tested with v5.7)
- GNU Make
- Google Chrome (latest stable)

### Configuration

<!-- How to set up the .env file. Never commit .env; only .env.example. -->

1. Copy the example environment file:
   ```bash
   cp docker/.env.example docker/.env
   ```
2. Set a strong `POSTGRES_PASSWORD`. The other values work as they are for local use.

### Running the project

<!-- Step-by-step. The whole project must start with a single command. -->

```bash
make          # build and start everything (same as `make up`)
make down     # stop; database data is kept
make fclean   # stop and delete images AND all data
```

Then open `https://localhost` in the latest stable Google Chrome.
The browser shows a warning because the TLS certificate is self-signed; accept it to continue.

## Resources

<!-- Classic references: documentation, articles, tutorials. -->

- TBD

### AI usage

<!-- Which AI tools were used, for which tasks and which parts of the project. -->

- Claude (Claude Code) was used to explain Docker/Nginx/Prisma concepts, review the Docker setup and draft configuration files; all code was reviewed and understood by the team.

## Team Information

<!-- For every member listed in the first line: role(s) + brief description of responsibilities.
     Required roles: Product Owner, Project Manager / Scrum Master, Tech Lead / Architect, Developers. -->

| Member | Role(s) | Responsibilities |
|---|---|---|
| &lt;login1&gt; | TBD | TBD |
| &lt;login2&gt; | TBD | TBD |
| &lt;login3&gt; | TBD | TBD |
| &lt;login4&gt; | TBD | TBD |
| &lt;login5&gt; | TBD | TBD |

## Project Management

<!-- How work was organised (task distribution, meetings), tools, communication channels. -->

- **Work organisation:** TBD
- **Project management tools:** TBD (e.g. GitHub Issues / Projects, Trello)
- **Communication channels:** TBD (e.g. Discord, Slack)
- **Workflow:** branches, commits, pull requests and reviews are described in [CONTRIBUTING.md](CONTRIBUTING.md)
- **Subject compliance:** tracked in [docs/REQUIREMENTS_CHECKLIST.md](docs/REQUIREMENTS_CHECKLIST.md)

## Technical Stack

<!-- Technologies used and justification for major choices. -->

| Layer | Technology | Why |
|---|---|---|
| Frontend | React + Vite + TypeScript + Tailwind CSS | Large ecosystem; Tailwind covers the subject's styling requirement |
| Backend | NestJS (TypeScript) | Clear module/controller/service structure, so the work splits well across the team; same language as frontend |
| Database | PostgreSQL + Prisma | Relational data (households, members, expenses); Prisma gives typed queries and migrations |
| Real-time | Socket.IO | Live updates of chores and lists between household members |
| Infrastructure | Docker Compose + Nginx | One-command start; Nginx handles HTTPS and is the only public entrypoint |

### Other significant libraries

- TBD

## Database Schema

<!-- Visual representation or description: tables and relationships, key fields and data types. -->

TBD

## Features List

<!-- Complete list of implemented features, who worked on each, brief description. -->

| Feature | Description | Team member(s) |
|---|---|---|
| TBD | TBD | TBD |

## Modules

<!-- All chosen modules, point calculation (Major = 2, Minor = 1), justification,
     implementation and who worked on each. Minimum 14 points.
     Custom "Modules of choice" need extra justification: why chosen, technical
     challenges, added value, and why it deserves Major/Minor status. -->

| Module | Type | Points | Team member(s) |
|---|---|---|---|
| TBD | Major / Minor | TBD | TBD |
| **Total** | | **TBD** | |

### Module details

<!-- Copy this block for each module. -->

#### TBD module name

- **Justification:** TBD
- **Implementation:** TBD
- **Team member(s):** TBD

## Individual Contributions

<!-- Detailed breakdown per member: features, modules, components implemented,
     challenges faced and how they were overcome. -->

### &lt;login1&gt;

- **Contributions:** TBD
- **Challenges:** TBD

### &lt;login2&gt;

- **Contributions:** TBD
- **Challenges:** TBD

### &lt;login3&gt;

- **Contributions:** TBD
- **Challenges:** TBD

### &lt;login4&gt;

- **Contributions:** TBD
- **Challenges:** TBD

### &lt;login5&gt;

- **Contributions:** TBD
- **Challenges:** TBD

## Additional Information

<!-- Optional: usage documentation, known limitations, license, credits. -->

- **Known limitations:** TBD
- **License:** TBD
