package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/placemat/v2/pkg/placemat"
)

var nodeListParams struct {
	JSON bool
}

// nodeListCmd represents the nodeList command
var nodeListCmd = &cobra.Command{
	Use:   "list",
	Short: "show node list",
	Long:  `show node list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var status []placemat.NodeStatus
		err := getJSON(cmd.Context(), "/nodes", nil, &status)
		if err != nil {
			return err
		}
		if nodeListParams.JSON {
			return json.NewEncoder(os.Stdout).Encode(status)
		}
		for _, s := range status {
			fmt.Println(s.Name)
		}
		return nil
	},
}

func init() {
	nodeCmd.AddCommand(nodeListCmd)
	nodeListCmd.Flags().BoolVar(&nodeListParams.JSON, "json", false, "show in JSON")
}
