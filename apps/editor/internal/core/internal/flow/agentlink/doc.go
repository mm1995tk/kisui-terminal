// Package agentlink is the editor's side of the coding agents that talk to it, as one piece
// of work with the outside: what they show in it through the control socket (the lines
// pointed at, a tour, the marks), the connection of a Claude Code to the IDE server with
// the calls it makes and the changes it waits for an answer to, and the place in a file that
// the person sends to an agent. What is shown, and the proposals as such, are in the
// features agent and proposal.
//
// Nothing here runs off the main loop, moves the focus, saves a file or writes the status
// line: the methods give back what is left to do as Outcomes, which state does (Agents.Did in
// internal/core/internal/state/agent.go).
package agentlink
