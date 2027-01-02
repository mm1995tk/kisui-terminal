# Limitations

These are the known limitations.

- Images and mermaid diagrams can be displayed only in terminals that support the Kitty graphics protocol (Kitty / Ghostty / WezTerm and so on).
- There is no built-in browser for showing web pages. Open them in an external browser ([External browser](browser.en.md)).
- In diff mode, you cannot yet send comments or reviews to a pull request.
- Comparing with the base of a pull request requires `gh` and `gh auth login` (for a GitLab merge request, `glab` 1.139.0 or later and `glab auth login`; for a pull request on Forgejo or Gitea, `tea` 0.13 or later and `tea login add`).
- Pull requests work on GitHub, GitLab, Forgejo and Gitea. On GitLab, viewed marks are kept on this computer, and requesting changes needs GitLab 19.2 or later ([Diff mode](review.en.md#gitlab-merge-requests)).
- On Forgejo and Gitea, viewed marks are kept on this computer, a comment goes on one line only (not on a range of lines or a whole file), and a thread cannot be resolved on Forgejo (on Gitea it needs 1.26 or later) ([Diff mode](review.en.md#forgejo-and-gitea-pull-requests)).
