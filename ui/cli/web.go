package cli

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/core/buildinfo"
	"github.com/mm1995tk/kisui-terminal/core/i18n"
	"github.com/mm1995tk/kisui-terminal/core/web"
)

// runWeb is "kisui web": a trial of the browser version. It serves the
// window's web files (--assets, the build of ui/gui) to browsers that open
// --host, and connects them to the machines from this machine.
func runWeb(args []string) int {
	fs := flag.NewFlagSet("web", flag.ContinueOnError)
	listen := fs.String("listen", "127.0.0.1:7878", "")
	host := fs.String("host", "", "")
	assets := fs.String("assets", "", "")
	cert := fs.String("cert", "", "")
	key := fs.String("key", "", "")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *assets == "" || *host == "" || (*cert == "") != (*key == "") {
		fmt.Fprintln(os.Stderr, i18n.T("web.usage"))
		return 2
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	srv, err := web.New(web.Options{
		Listen: *listen, Host: *host, Assets: os.DirFS(*assets), Kisui: self,
		Suffix: buildinfo.Suffix(), CertFile: *cert, KeyFile: *key, Log: os.Stderr,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Fprintln(os.Stderr, i18n.T("web.login")+" "+srv.LoginURL(ln.Addr().String()))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Serve(ctx, ln); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
