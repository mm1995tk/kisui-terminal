# Diff mode

Diff mode switches the whole editor into a view for reviewing changes.
Diff mode compares two sides. The left (before) is `HEAD` or the base of a pull request, and the right (after) is the working tree or `HEAD`.
These three pairs are available, all on the same screen:

| Pair (left ← right) | What it shows |
| --- | --- |
| PR base ← working tree | What the pull request becomes once everything here is pushed |
| PR base ← `HEAD` | The pull request as a reviewer sees it now (when everything is pushed) |
| `HEAD` ← working tree | The changes not committed yet |

How you open it decides the first pair.

| Key | First pair | Requires |
| --- | --- | --- |
| `Space g h` | `HEAD` ← working tree | `git` |
| `Space g p` | PR base ← working tree | `git`, `gh` (after `gh auth login`). On GitLab, `glab` (after `glab auth login`; see [GitLab merge requests](#gitlab-merge-requests)). On Forgejo and Gitea, `tea` (after `tea login add`; see [Forgejo and Gitea pull requests](#forgejo-and-gitea-pull-requests)) |

- `Space g x` (`x` in CHANGES) switches to the next pair in the order of the table above.
- When the current branch has no pull request, only `HEAD` ← working tree is available. `Space g x` says "This branch has no pull request" and stays.
- The commands `:gitdiff head`, `:gitdiff pr` and `:gitdiff pr-head` (in `[keys.*]` or `shj exec`; PR base ← `HEAD` is also in the command palette) open a pair directly (`HEAD` ← working tree, PR base ← working tree, PR base ← `HEAD`). When it is already open, they reload the list.
- Pressing the key you opened it with (the key of the pair with the same left side) while diff mode is open closes it. Pressing the other key switches to its first pair.
- When the right side is the working tree, you can edit and save the right side (the working tree file) in place.
- When the right side is `HEAD`, it shows the file as `HEAD` has it and cannot be edited. The file name row says `HEAD · read-only`, and typing shows "cannot be edited" in the status line. You can still move, select, search and copy.
- When `HEAD` is one of the two sides and is not the same commit as its remote (the upstream of the branch, or the head of the pull request when its branch is not the one checked out), whether ahead, behind or diverged, the whole pane of the `HEAD` side turns gray, and a band under the header says why (for example "HEAD does not match origin/feature (2 commits ahead, not pushed)"). It goes back to normal when you push or pull. Without `HEAD` on either side (PR base ← working tree), or on a branch without an upstream, nothing changes. Nothing is fetched: it is compared with the remote as this repository last saw it.

## Screen

From top to bottom:

| Area | Content |
| --- | --- |
| Header | The two sides compared (left ← right, such as `main (PR base) ← HEAD (read-only)`). For a pull request, it also shows `PR #number`, the title, the state and the author |
| Left sidebar | The file tree in the upper 70%, CHANGES (the list of changed files) in the lower 30% |
| Center | The diff. A change-position bar runs along the right edge |
| Help line | The keys available now |
| Status line | The mode and messages |

- Files with no changes open in the normal editor.
- Files with changes open as a whole-file **Split** (the left side on the left, the right side on the right).
- A new file (including untracked files when the right side is the working tree) opens in a single editor, whatever the pair. Lines are not colored. The bar on the right edge is all green, and the file name row above shows `+N` / `-N`. When the base is `HEAD`, once you commit the file it is displayed like the other changed files.
- When the base is a PR base, PR comments also appear on the correct lines of a new file opened in a single editor. You can add comments and replies too.
- Files only in the working tree (files git does not track) appear only when the right side is the working tree.
- The diff updates immediately when you edit.
- CHANGES updates when you save, when an external change is detected, and every few seconds.

### CHANGES

It is shown as a folder tree, like the file tree.
A folder with only one child is collapsed into one row, such as `internal/config`.

A file row shows a status letter, the file name, the number of added lines `+N` and the number of removed lines `-N`. A file with marks of an agent shows their number left of them, as `◆2` ([Marks](agent.md#marks)).

| Letter | Status |
| --- | --- |
| `M` | Modified |
| `A` | Added (including untracked) |
| `D` | Deleted |
| `R` | Renamed |

The right end of the heading shows the current pair. `DIFF` is `HEAD` ← working tree, `PR` is PR base ← working tree, and `PR←HEAD` is PR base ← `HEAD`.

When you open a file from CHANGES, the cursor is placed on the first changed line of the file.
For a change that only removes lines, it is placed on the line after it.
A file already open in a tab keeps its cursor position.

In Helix mode, `Space g c` moves to CHANGES. From the file tree, `Tab` also moves there.

### Split and Unified

Switch with any of these:

- `s` in CHANGES
- The command palette ("Diff: Toggle split / unified view")
- Click the file name row above the diff (for a new file opened in a single editor there is nothing to switch to, so `[split ⇄ unified]` at the right of the row is not shown and clicking does nothing)

You can edit in Unified too. Deleted lines are interleaved as read-only lines.

### The left side

In Split, the left side (before the change) can hold the cursor too, so you can select text there and copy it (to bring back a deleted line, for example).

- Move to it with `Space w h` or a click. Back to the right side with `Space w l` or a click on it. `Space w w` switches
- Move, select (keys, mouse drag, and double-click for a word) and copy (`y`) as on the right side. Search works there too
- It cannot be edited. A key that would change it shows "cannot be edited" in the status line
- The cursor is on one side at a time: the cursor and the current line are shown on that side only, and the status line shows its position
- There is no left side in Unified or for a new file

### Change-position bar

One column at the right edge of the diff shows where the changes are in the whole file.

| Color | Kind of change |
| --- | --- |
| Green | Additions only |
| Red | Deletions only |
| Blue | Rewrites (lines exist on both sides). Also blue when one cell mixes several kinds |

- The height of the bar corresponds to the whole file. When the file is longer than the screen, one cell groups several lines.
- The range currently displayed has a lighter bar background.
- Clicking the bar scrolls to that position.

### Intra-line diff

On a line where only part of it changed, the changed part is highlighted in a color stronger than the line background.
The left (base) uses the deletion color, and the right (current file) uses the addition color.

- The comparison is between the lines paired side by side in Split. Unified uses the same pairs.
- A pair with less than half of its characters in common is treated as unrelated, and only the whole-line color is used.
- Lines longer than 400 characters use only the whole-line color.
- When very many lines changed, the amount compared at once is limited. The remaining lines are compared little by little on each edit or refresh.

## Comparison base

| Pair | Content |
| --- | --- |
| `HEAD` ← working tree | Compares `HEAD` with the working tree. Includes untracked files |
| PR base ← working tree | Compares `git merge-base <PR base> HEAD` with the working tree. Includes untracked files |
| PR base ← `HEAD` | Compares `git merge-base <PR base> HEAD` with `HEAD`. Uncommitted changes and untracked files do not appear |

PR base ← working tree gives the diff shown on GitHub's PR page plus your uncommitted changes. PR base ← `HEAD` is the diff shown on GitHub's PR page, once everything is pushed.
Even if you merge the base branch, the diff shows only your own changes.

The pull request opened with `Space g p` is chosen as follows:

- If the current branch has exactly one pull request, it opens that one without showing a list.
- If it has several, you choose from a list of only those pull requests.
- If it has none, you choose from the repository's pull request list.
- "Diff: Pick a PR from the list and compare" in the command palette lets you choose from the repository's list. The command `:pr <number>` (in `[keys.*]` or `shj exec`) opens the pull request with that number.

### A pull request on a different branch

If you choose a pull request that differs from the current branch, shijimi runs `gh pr checkout <number>` (on GitLab, `glab mr checkout <number>`; on Forgejo and Gitea it checks the branch out with git, see [Forgejo and Gitea pull requests](#forgejo-and-gitea-pull-requests)) and then opens it.

- If there are uncommitted changes, the status line asks "Stash the uncommitted changes and switch? (y/n)".
    - `y`: runs `git stash push -u -m "shijimi: changes before switching to PR #<number>"`, then checks out.
    - `n`: cancels the switch.
- If `gh pr checkout` fails and you stay on the original branch, the stashed changes are restored with `git stash pop`. If they cannot be restored, the status line tells you the changes are in the stash.
- If there are unsaved files, it does not switch. Save them first.
- If there are unsent comments for another pull request, it asks "PR #N has M unsent comments. Discard them and open PR #N? (y/n)". It asks in the same way while you are writing a comment or a review; answer it after the input closes. Merely switching the base to `HEAD` does not discard unsent comments.
- In other situations (switching the base, closing diff mode, quitting shijimi), it never stashes or commits automatically.

### PR and local divergence

When the local `HEAD` differs from the latest commit of the PR, the status line shows the following:

| State | Display | `r` in CHANGES |
| --- | --- | --- |
| The PR is ahead | "The PR was updated. Press r to pull" | Runs `git pull --ff-only`, then reloads |
| The local branch is ahead | "There are N unpushed commits" | Reloads only |
| Both are ahead | "The local branch and the PR have diverged" | Reloads only (does not pull) |

To compare, it runs `git fetch` for the latest commit of the PR and the base branch.

In a folder that is not trusted ([Trusting a folder](config.md#trusting-a-folder), also one that opened without asking), `git fetch` runs as the folder's `.git/config` says, so before the PR opens it asks whether you trust the folder.

- **Trust**: the folder is trusted, and the PR is fetched and compared as usual.
- **Don't trust**: nothing is fetched, and it compares with what the repository has. The status line says the PR was not fetched ("cannot compare" when the latest commit of the PR is not in the repository, "compares with the local base, which may be old" when it is), before the notes about divergence above. It does not switch to the branch of a PR of another branch (nor stash), and `r` reloads without pulling. Until you quit shijimi-editor, opening a PR again does not ask. When you trust the folder with `Space o f`, the PR shown is fetched and compared again.

## Review

When the base is a pull request base, `Space v` opens the review menu.
The right side is an editor, so review operations are gathered in this menu to avoid clashing with editing keys.

| Key | Action |
| --- | --- |
| `Space v c` | Comment on the cursor line or the selected range. With the cursor on the left side, the comment goes on lines of the left side (the base) |
| `Space v C` | Comment on the whole current file |
| `Space v t` | Open the thread on the cursor line as a card (a thread on the line of the side the cursor is on). If there is none on the line, choose from the file's comment list |
| `Space v v` | Mark as viewed / unmark |
| `Space v A` | Approve and submit |
| `Space v R` | Request changes and submit |
| `Space v S` | Submit as comments only |
| `Space v y` | Copy the PR URL |
| `Space v o` | Open the PR in the external browser. Over SSH, or if it cannot be opened, the URL is copied instead |

- The range is the editor selection (made with `x` and so on) as is.
- When CHANGES has focus, `Space v C`, `t` and `v` act on the selected file.

### Files you can comment on

GitHub comments attach to line numbers of the PR's latest commit.
If you edit or commit locally, the working tree's line numbers drift from them.
So you can comment only on **files whose working tree content is the same as the PR's latest commit**. The same applies to applying suggestions.
When the right side is `HEAD` (PR base ← `HEAD`), the content of `HEAD` is compared instead of the working tree.

Files whose content differs are displayed as follows:

- A `✎` appears next to the file name in CHANGES and in the file name row above the diff.
- Existing comments are not shown beside lines. The file name row summarizes them as "● 3 comments (not shown on lines; list with Space v t)".
- If you try to comment, the status line says "This file has local changes, so you cannot comment on its lines".

This is re-evaluated on every save and every reload. If you revert the local changes, you can comment again.
You cannot comment on files with unsaved changes either.

GitHub accepts comments only around the diff (the changed lines and 3 lines before and after). On other lines, the status line says so.

### Showing comments

| Place | Display |
| --- | --- |
| Left of the line number | `●` on lines with comments. The left side (the base) and the right side number their lines separately, so in Split a comment on a line of the left side is shown on the left, and one on a line of the right side on the right. In Unified, a deleted line shows the comments on that line of the left side, an added line those on that line of the right side, and an unchanged line both |
| File name row above the diff | "● 2 file comments" if there are comments on the whole file |
| CHANGES row | `✓` (viewed), `●N` (number of comments) |
| CHANGES heading | `viewed 2/5` (`✓2/5` when narrow) |
| Right of the status line | "3 unsent comments" |

### Cards

Comments are shown in a card, similar to the LSP hover.
Open it by clicking `●` or with `Space v t`.

It also opens when you hover the mouse over `●` (when `mouse-hover` is enabled). This card is read-only and takes no keys. Pressing a key closes it and passes that key to the editor. It also closes when the pointer leaves the card.

- Comments are rendered as Markdown.
- Mermaid code blocks are rendered as diagrams (using the same component as the Markdown preview; without `mermaid-command`, the source is shown).

While a card is open, it receives the following keys:

| Key | Action |
| --- | --- |
| `r` | Reply (edit, for an unsent comment) |
| `x` | Resolve / mark unresolved (delete, for an unsent comment) |
| `s` | Apply the suggestion to the local file and save |
| `Enter` | Move the cursor to that line |
| `j` / `k`, `Ctrl+D` / `Ctrl+U` | Scroll |
| `Esc` | Close the card |
| `?` | Show the list of the card's keys at the bottom right of the screen. `Esc` or `?` closes only the list |

Any other key closes the card and is passed to the editor.

### Writing comments

The body of a comment, reply or review is written in an input box. Below the input box is a preview that looks like a card.

| Key | Action |
| --- | --- |
| `Ctrl+Enter` / `Alt+Enter` | Submit (a comment goes into the unsent list) |
| `Enter` / `Shift+Enter` / `Ctrl+J` | New line |
| `Ctrl+S` | Insert a ```` ```suggestion ```` block containing the original lines of the selected range |
| `Esc` | Cancel |

- Comments on lines, ranges and files are not sent immediately. You send them together as a review with `Space v A` / `R` / `S`.
- Replies and resolving are sent immediately.
- When sending fails, the partially built review on GitHub is deleted and the unsent comments are kept.
- If your own draft review (pending) remains on GitHub, shijimi does not send. Submit or discard it on GitHub's PR page.
- For comments on the left (base) side of a file and for outdated comments, `Enter` only opens the file and does not move the cursor.

## GitLab merge requests

When the repository is on GitLab, merge requests take the place of pull requests, on the same screen and with the same keys. [glab](https://gitlab.com/gitlab-org/cli) is used in place of GitHub's `gh`.

### Setup

- Install `glab` 1.139.0 or later and run `glab auth login`. For a GitLab server of your own, run `glab auth login --hostname <host>`. The token needs the `api` scope.
- `glab` holds the token. shijimi-editor does not read it, and you do not write it in the settings.
- For a GitLab installed under a folder of its server (`https://example.com/gitlab/`), set the folder in your own settings of `glab`: `glab config set --global --host example.com subfolder gitlab`. shijimi-editor reads it from there (`glab config get`, run outside the repository), not from the settings of the repository (`.git/glab-cli/config.yml`).

### Which repositories are on GitLab

The host name in the URL of the remote `origin` decides.

| Host of `origin` | Treated as |
| --- | --- |
| `gitlab.com` | GitLab |
| A host you gave `"gitlab"` in `[pr.hosts]` | GitLab |
| `codeberg.org`, `gitea.com`, and a host you gave `"forgejo"` or `"gitea"` in `[pr.hosts]` | Forgejo or Gitea ([Forgejo and Gitea pull requests](#forgejo-and-gitea-pull-requests)) |
| Anything else (`github.com`, GitHub Enterprise, an SSH alias, no `origin`, and so on) | GitHub (`gh`, as before) |

For a GitLab server of your own, and for a URL that uses an SSH alias (a `Host` of `~/.ssh/config`), write the host name in your own `config.toml`. It cannot be written in a project's `.shijimi-editor/`.

```toml
# ~/.config/shijimi-editor/config.toml
[pr.hosts]
"git.example.com" = "gitlab"   # the host name as it is in the URL of origin (without the port)
"gitlab-work" = "gitlab"       # an SSH alias
```

- A host name that looks like GitLab, such as `gitlab.example.com`, is still treated as GitHub unless you write it here. The URL is chosen by the repository, and it alone must not decide which command runs with your token.
- The value is `"gitlab"`, `"forgejo"`, `"gitea"` or `"github"`.

### Differences from GitHub

| Feature | On GitLab |
| --- | --- |
| Fetching the latest commit of the PR | `git fetch origin refs/merge-requests/<number>/head` |
| Showing comments | Only the threads on a line, a range or a file of the diff are shown. Comments on the merge request as a whole are not (nor are they on GitHub) |
| viewed (`Space v v`) | GitLab's API does not have it, so it is kept on this computer (`~/.local/state/shijimi-editor/pr-viewed/`). It is separate from "Viewed" on GitLab's page, and no other person or computer sees it. When a later commit changes the content of the file, the mark goes away |
| Sending a review | The comments are made as draft notes and published together. The body of the review becomes one comment on the merge request |
| `Space v A` (approve) | Publishes the drafts and approves the merge request. If you have approved it already, the approval stays as it is |
| `Space v R` (request changes) | Publishes the drafts and sets your review state to "requested changes". It needs GitLab 19.2 or later. On an older GitLab nothing is sent and the status line says so (send it as a comment with `Space v S`). When GitLab does not take the request for changes (you are not a reviewer of the merge request, or may not request changes on it), only the comments are published: after sending, shijimi-editor reads your reviewer state on GitLab, and the status line says so when it is not "requested changes" |
| A failed send | The drafts that were made are deleted, and the approval is taken back if one was made. The unsent comments stay |
| Drafts not yet published | If you have draft comments left on GitLab, nothing is sent (they would be published along with the review). Publish or discard them on GitLab's page |
| A push after loading | If the merge request has new commits since it was loaded, nothing is sent. Reload with `r`, then send |

`glab` does not run in a folder that is not trusted, until you trust it (`Space o f`): the merge requests are not shown there. A folder whose repository has settings of `glab` (`.git/glab-cli/config.yml`) asks whether you trust it when it opens. shijimi-editor gives `glab api` and `glab mr checkout` the host and the project of `origin` (`--hostname`, `--repo`), so another remote of the repository does not choose them.

## Forgejo and Gitea pull requests

When the repository is on Forgejo (Codeberg, or a server of your own) or on Gitea, its pull requests are handled on the same screen and with the same keys. [tea](https://gitea.com/gitea/tea) is used in place of GitHub's `gh`.

### Setup

- Install `tea` 0.13 or later and add a login for the server: `tea login add` (for Codeberg, the URL is `https://codeberg.org`). The token needs read and write access to `repository`, and read access to `user`.
- `tea` holds the token. shijimi-editor does not read it, and you do not write it in the settings.
- `tea` finds the login by the URL of the remote `origin`. When it has no login for that server, the request reaches no repository (every request names the repository of `origin`), and the status line shows the error, or says to add a login.

### Which repositories are on Forgejo or Gitea

The host name in the URL of the remote `origin` decides, as with GitLab.

| Host of `origin` | Treated as |
| --- | --- |
| `codeberg.org`, `gitea.com` | Forgejo or Gitea |
| A host you gave `"forgejo"` or `"gitea"` in `[pr.hosts]` | Forgejo or Gitea |

For a server of your own, and for a URL that uses an SSH alias, write the host name in your own `config.toml`. It cannot be written in a project's `.shijimi-editor/`.

```toml
# ~/.config/shijimi-editor/config.toml
[pr.hosts]
"code.example.com" = "forgejo"   # the host name as it is in the URL of origin (without the port)
"git.example.org" = "gitea"
```

- A host name that looks like Forgejo, such as `forgejo.example.com`, is still treated as GitHub unless you write it here, for the same reason as with GitLab.
- `"forgejo"` and `"gitea"` are handled the same way: either does for either server.

### Differences from GitHub

| Feature | On Forgejo and Gitea |
| --- | --- |
| Fetching the latest commit of the PR | `git fetch origin refs/pull/<number>/head`, as on GitHub |
| A pull request on a different branch | shijimi-editor checks it out with git, not with `tea pr checkout` (which leaves no local branch of the pull request's name). A pull request from the repository itself becomes its branch, following `origin`. One from a fork becomes a local branch of the name of its head that pulls from `refs/pull/<number>/head`; you cannot push to the fork from it. If a local branch of that name already exists and is not this pull request's, nothing is switched and the status line says so |
| Threads | The API has comments, not threads. As on the web page, the comments on the same line of the same file are one thread |
| Outdated comments | The server keeps the line number a comment had when it was written. A comment written at an older commit is shown on the line it is about in the latest commit (followed with `git diff` from the commit of its review, so lines added or removed above it are counted). If that line has changed since, or the commit of the review is not in the local repository (for example after a force push), it is listed as outdated |
| Comments on the base side | A comment on the old side of a line the pull request does not change (the web page lets you write one on either side) is shown on that line of the latest commit. One on a line the pull request removes stays on the base side. One written at an older commit is shown only when the text of the line that was found is the text of the line the comment was written on (the server keeps it with the comment); when it differs or cannot be checked, the comment is listed as outdated (when the base branch has changed since, the line number points at another line) |
| Comments on a range of lines, or on a whole file | Not made: `Space v c` with lines selected and `Space v C` say so. A comment goes on one line. Of the comments an agent proposes, a range becomes a comment on its last line, and one on a whole file is left out |
| viewed (`Space v v`) | The API does not have it, so it is kept on this computer (`~/.local/state/shijimi-editor/pr-viewed/`). It is separate from "Viewed" on the web page, and no other person or computer sees it. When a later commit changes the content of the file, the mark goes away |
| Replying (`r` on a card) | Needs Forgejo 7.0 or later, or Gitea 1.27 or later. On an older server the status line says so |
| Resolving (`x` on a card) | Forgejo's API cannot resolve a comment: the status line says so, with the URL of the pull request. On Gitea it needs 1.26 or later |
| Sending a review | One request with every comment. `Space v R` (request changes) needs a body. You cannot approve, or request changes on, your own pull request (the server refuses) |
| A review not yet sent | If you have a pending review left on the server (started on the web page), nothing is sent (its comments would go out along with this review). Send or discard it on the web page |
| A failed send | If the request left a pending review behind, it is deleted. The unsent comments stay |
| A push after loading | If the pull request has new commits since it was loaded, nothing is sent. Reload with `r`, then send |

In a folder that is not trusted, only the requests to the API (`tea api`) run, with the same restriction on the git that `tea` runs. The checkout and the fetch do not run.

## CHANGES keys

| Key | Action |
| --- | --- |
| `j` / `k` | Move (stops on folder rows too; skips the inside of closed folders) |
| `g` / `G` | Top / bottom |
| `h` | Close the folder. On a closed folder or a file row, moves to the parent folder |
| `Enter` | Open the file. On a folder row, toggle open/closed |
| `l` | Open the file. On a folder row, open it |
| `s` | Toggle split / unified |
| `r` | Refresh the list (for a pull request, it may pull as in the table above) |
| `x` | Switch what is compared (same as `Space g x`) |
| `Space g h` / `Space g p` | Switch the comparison base (the one shown now: reload) |
| `Space g q` | Close diff mode |
| `Space v` | Review menu |
| `Tab` | To the file tree |
| `Esc` | To the editor |
| `?` | Show the list of the CHANGES keys at the bottom right of the screen. `Esc` or `?` closes it |

Inside kisui-terminal, when kisui-terminal shows CHANGES itself, its own `?` list appears instead.

## Mouse

- Clicking a folder row in CHANGES toggles it (`▾` when open, `▸` when closed). The open/closed state is kept across list refreshes and base switches.
- Dragging the border between the sidebar and the diff changes the sidebar width.
- Dragging the border between the file tree and CHANGES (the CHANGES heading row) changes the ratio of their heights. In the resize mode (`Space w r`), `↑` `↓` also move it while the explorer or CHANGES has focus. Pressing `=` restores 7:3.
- In split view, dragging the `│` between left and right changes the widths of the base and the working tree. In the resize mode (`Space w r`), `←` `→` also move it while the editor has focus. The widths are kept until you quit the editor, and pressing `=` in resize mode restores an even split. It has no effect in unified view.
