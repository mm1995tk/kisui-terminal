# Limitations

These are the known limitations.

- Images and mermaid diagrams can be displayed only in terminals that support the Kitty graphics protocol (Kitty / Ghostty / WezTerm and so on).
- There is no built-in browser for showing web pages. Open them in an external browser ([External browser](browser.md)).
- In diff mode, you cannot yet send comments or reviews to a pull request.
- Comparing with the base of a pull request requires `gh` and `gh auth login` (for a GitLab merge request, `glab` and `glab auth login`).
- Pull requests work on GitHub and GitLab. On GitLab, viewed marks are kept on this computer, and requesting changes needs GitLab 19.2 or later ([Diff mode](review.md#gitlab-merge-requests)).
