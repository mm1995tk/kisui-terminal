// Package support holds, in the packages below it, what kisui-terminal and
// shijimi-editor share. A package here knows neither app: each app passes in
// what is its own (such as its version). Put something here only when both apps
// use it and it means the same in both.
//
// support/ui is not Go: it is the parts and the look of the web UI that the
// window of kisui-terminal and the apps in its panes share.
package support
