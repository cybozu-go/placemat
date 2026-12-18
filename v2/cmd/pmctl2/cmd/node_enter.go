package cmd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"

	"github.com/cybozu-go/placemat/v2/pkg/placemat"
	"github.com/cybozu-go/placemat/v2/pkg/util"
)

func ptyPath(host string) string {
	return filepath.Join("/tmp", "placemat_"+host)
}

// nodeEnterCmd represents the nodeEnter command
var nodeEnterCmd = &cobra.Command{
	Use:   "enter NODE",
	Short: "connect to a VM with serial console",
	Long:  `connect to a VM with serial console`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("node name not specified")
		} else if len(args) > 1 {
			return errors.New("too many arguments")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		node := args[0]
		var status placemat.NodeStatus
		err := getJSON(cmd.Context(), "/nodes/"+node, nil, &status)
		if err != nil {
			return err
		}
		sock := status.SocketPath
		_, err = os.Stat(sock)
		if os.IsNotExist(err) {
			return errors.New(`unable to connect to "` + node + `"`)
		}

		pty := ptyPath(node)
		defer os.Remove(pty)

		g, ctx := errgroup.WithContext(cmd.Context())
		g.Go(func() error {
			_, err := util.CommandOutput(ctx, "socat", "UNIX-CONNECT:"+sock, "PTY,link="+pty)
			return err
		})

		g.Go(func() error {
			// wait for creating a pty file
			select {
			case <-time.After(1 * time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}

			cmd := exec.CommandContext(ctx, "picocom", "-e", "q", pty)
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err := cmd.Run()
			if err != nil {
				return err
			}
			return errDetached
		})

		err = g.Wait()
		if errors.Is(err, errDetached) {
			return nil
		}
		return err
	},
}

// errDetached is returned when picocom exits to stop socat.
var errDetached = errors.New("detached from the console")

func init() {
	nodeCmd.AddCommand(nodeEnterCmd)
}
