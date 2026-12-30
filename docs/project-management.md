# YASS and your project management system

Building software sits inside a bigger product development life cycle. Ideas wait in a backlog. Some get picked, shaped, planned and built. People outside the code (product, design, leadership, support) follow along on a board or project. Most teams run that outer loop in a project management system:

- **Jira**, the most used among developers;
- **Linear**, strong in smaller companies;
- **GitHub Issues and Projects**, or **GitLab** issues and boards, next to the code;
- **Azure Boards**, in Azure DevOps shops;
- **Asana**, **ClickUp** and **monday.com**, shared with teams beyond engineering;
- **Trello**, for a simple kanban board.

YASS covers the inner loop: one change, shaped, planned and built, with progress next to the code. It doesn't replace your project management system. It fits inside it. When work starts from a card or issue there, your agent keeps it up to date at the few moments people outside the repo care about, and everything finer stays in the files.

- **The `yass` binary never calls your project management system.** Your agent does, through whatever its harness can reach: a connector (MCP), an API, a CLI. The binary only checks the settings and says where a change's card should be.
- **The board is yours.** It's where people file and follow the big pieces of work, not a mirror of everything being built. A change that starts from a card or issue keeps it moving. A change without one is normal: its files track it, and your agent creates a card only if you ask. Not every card needs a change folder: one you think through with your agent and land as plain pull requests still moves through the board (Planning while you shape it, Implementing while it's built, Done when its last pull request merges).
- **Where things stand is both together.** Ask "where are we?" and `yass-status` reads the board and the yass files as one set of work: cards with no change yet, and changes with or without a card, each listed once.
- **Files stay the source of truth.** Nothing on the board changes your plans on its own. When something changes there, tell your agent, and it proposes how to revise the plan.
- **Ask your agent to connect it.** "Connect our Trello board", or "connect Jira", runs the [`yass-init`](../kit/.agents/skills/yass-init/SKILL.md) playbook.

The playbooks and settings call this a *tracker*, which is short and clear to an agent.

## Where the settings go

A yass folder names its system under `tracker:`, in a `settings.yaml` inside the folder (or in the `yass.yaml` that points to it). There's one per yass folder. A repo with several yass folders (a monorepo, or public and private plans) can give each its own.

```yaml
# yass/settings.yaml
tracker:
  trello:
    board: https://trello.com/b/AbC123/payments
    lists: { ideas: 64f0…, will-do: 64f1…, planning: 64f2…, implementing: 64f3…, done: 64f4… }
```

A change's card or issue is its `source:` (`yass new "<title>" --source <link>`).

**Private plans keep their project management private.** With plans kept outside the repo, the settings go in the plans folder's `settings.yaml`, committed with the plans. The public repo's `yass.yaml` says only where the plans are, and `yass status` notes it when a committed one carries more ([details](separate-plans.md#settings-stay-with-the-plans)). In that setup, agents never put a board or card link in the code repo.

## Trello: built in

YASS has opinions about a Trello board, so there's nothing to design:

| List | Holds |
|---|---|
| Ideas | the backlog |
| Will Do | ideas you plan to work on |
| Planning | changes being shaped or planned; their PRD and plan may be in review |
| Implementing | changes being built; pull requests may be up |
| Done | finished changes; archive the list on Trello whenever it gets long |

`yass-init` adopts a board you give it:
- A blank board gets the five lists.
- An existing board is matched by list names.
- When the lists don't fit, it shows you the mismatch and asks.

The settings land in the yass folder's `settings.yaml`.

A top-level change has at most one card. As the change moves, the agent moves the card and comments only at these moments:

| When | The card |
|---|---|
| shaping or planning starts on a card in Will Do | moves to Planning, with a comment that planning has begun |
| the plan's pull request is up, then merges | a comment linking it for review, then one saying the plan is accepted |
| building starts | moves to Implementing |
| a code pull request is up, then merges or closes | a comment each time, with the link |
| the change's archive merges | moves to Done |

A large change's pieces can have cards of their own, which move the same way; a piece's card moves to Done when the piece is done and its pull request merged. When a new piece clearly covers an existing card, the agent links it, and when it's unclear, it asks. Otherwise pieces roll up to their change's card, so breaking a card's work down adds no noise to the board.

**Two agents, one board.** Before every move, the agent checks the card is where it should be: in Will Do before Planning, in Planning before Implementing. If it's somewhere else, someone else (another agent, or a person) has probably picked it up, so the agent stops and asks instead of duplicating the work. `yass status <change>` prints the column a change's card belongs in (`card: … (column: Implementing)`), and `yass-status` points out cards that are out of step. It's optimistic, not a lock: Trello can't move a card only if it's still where you last saw it.

## Jira, Linear and the rest: your workflow

Jira, Linear, GitHub Projects, Azure Boards and the others are set up differently in every organization: projects, issue types, hierarchies, statuses, required fields. So YASS bakes none of it in. Instead, `yass-init` interviews you once about:

- which project or team this yass folder's work belongs to, and how work maps (which issues changes start from; pieces as sub-tasks or stories under an epic, or not at all);
- which status or transition matches each YASS moment (planning starts, a pull request up or merged, building starts, archived);
- what to comment, and what to leave to your process (fields, assignees, sprints).

The agent writes that down as your team's workflow in the yass folder's `team.md`, under `## Project management`, and shows it to you. `team.md` sits beside `settings.yaml` and is committed with the plans: your team reviews it like any plan, and every teammate's agent follows the same one. With plans kept outside the repo, it's in the plans folder, as private as they are. The playbooks then follow it at the same moments as Trello's, with the same check before each change of status. When `team.md` already has a workflow, setting up asks nothing about it. If your team wants an issue for every change, say so in the interview, and the workflow will.

Only identifiers go in `settings.yaml`, named after the tool. YASS stores them as they are and never checks them:

```yaml
tracker:
  jira:
    site: https://acme.atlassian.net
    project: PAY
```

The workflow belongs to the team, and a team of one is fine: a solo developer keeps theirs in `team.md` too. To change it, edit `team.md` in a pull request, or run `yass-init` again.
