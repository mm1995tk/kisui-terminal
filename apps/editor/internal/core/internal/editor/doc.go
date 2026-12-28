// Package editor is the editor itself: Core, the state that decides what is
// shown, and all it does. It connects the features (feature), the connections to
// the outside (port) and what they share (base): it hands each what happened and
// carries out the Outcomes they give back. "The core" in the comments here is a
// Core. The UIs see it through internal/core, which names what they may use.
package editor
