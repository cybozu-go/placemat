package cmd

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/placemat/v2/pkg/placemat"
)

// nodeShowCmd represents the nodeShow command
var nodeShowCmd = &cobra.Command{
	Use:   "show NODE",
	Short: "show node info",
	Long:  `show node info`,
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
		return json.NewEncoder(os.Stdout).Encode(status)
	},
}

func init() {
	nodeCmd.AddCommand(nodeShowCmd)
}
