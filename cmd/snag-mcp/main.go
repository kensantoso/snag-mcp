// Command snag-mcp is an MCP server for shopping at Bunnings in person.
//
// It answers from the same public APIs the Bunnings website uses, with the
// guest token any anonymous visitor gets: no account, no key, no browser.
// Every answer is limited to stores near the user, so an assistant cannot
// suggest something that is only sold on the other side of the country.
//
// Transport is stdio: the MCP client launches this as a subprocess.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/kensantoso/snag-mcp/internal/bunnings"
	"github.com/kensantoso/snag-mcp/internal/geo"
	"github.com/kensantoso/snag-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const version = "0.3.1"

func main() {
	var (
		configPath  = flag.String("config", tools.DefaultConfigPath(), "where the user's location is remembered")
		showConfig  = flag.Bool("config-path", false, "print the config location and exit")
		setLocation = flag.String("set-location", "", "save a postcode or suburb as the location and exit")
		setStore    = flag.String("set-store", "", "save a store id or name near the location as the preferred store, or none to forget it, and exit")
		concurrency = flag.Int("concurrency", 4, "most requests to Bunnings in flight at once")
	)
	flag.Parse()

	if *showConfig {
		fmt.Println(*configPath)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// More than a handful in flight is not ours to take from someone else's
	// website.
	if *concurrency < 1 || *concurrency > 8 {
		fatal("-concurrency must be between 1 and 8")
	}
	deps := &tools.Deps{API: bunnings.New(*concurrency), ConfigPath: *configPath}

	if *setLocation != "" {
		p, err := geo.Resolve(*setLocation)
		if err != nil {
			fatal("%v", err)
		}
		if err := deps.SaveLocation(p); err != nil {
			fatal("%v", err)
		}
		// stderr: stdout is reserved for the protocol, even in a one-shot.
		fmt.Fprintf(os.Stderr, "location saved: %s, in %s\n", p.Label(), *configPath)
	}
	if *setStore != "" {
		if err := saveStore(ctx, deps, *setStore); err != nil {
			fatal("%v", err)
		}
	}
	if *setLocation != "" || *setStore != "" {
		return
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "snag", Version: version}, nil)
	tools.Register(server, deps)
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		fatal("server: %v", err)
	}
}

// saveStore resolves want near the saved location, which must be set first,
// and saves it as the preferred store; "none" forgets it.
func saveStore(ctx context.Context, d *tools.Deps, want string) error {
	if strings.EqualFold(want, "none") {
		fmt.Fprintln(os.Stderr, "preferred store forgotten")
		return d.SaveStore(nil)
	}
	p := d.SavedLocation()
	if p == nil {
		return fmt.Errorf("no location saved: pass -set-location as well")
	}
	s, err := d.ResolveStore(ctx, *p, want)
	if err != nil {
		return err
	}
	if err := d.SaveStore(&s); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "preferred store saved: %s (%s)\n", s.Name, s.ID)
	return nil
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "snag-mcp: "+format+"\n", args...)
	os.Exit(1)
}
