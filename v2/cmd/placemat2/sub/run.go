package sub

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/cybozu-go/log"
	"github.com/gin-gonic/gin"

	"github.com/cybozu-go/placemat/v2/pkg/placemat"
	"github.com/cybozu-go/placemat/v2/pkg/types"
	"github.com/cybozu-go/placemat/v2/pkg/vm"
)

func subMain(args []string) error {
	if !config.debug {
		gin.SetMode(gin.ReleaseMode)
	}

	return run(args)
}

func run(yamls []string) error {
	if len(yamls) == 0 {
		return errors.New("no YAML files specified")
	}

	// make all YAML paths absolute
	for i, p := range yamls {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		yamls[i] = abs
	}

	err := os.Chdir(filepath.Dir(yamls[0]))
	if err != nil {
		log.Warn("cannot chdir to YAML directory", map[string]any{
			log.FnError: err.Error(),
		})
	}

	if config.cacheDir == "" {
		if os.Getenv("SUDO_USER") != "" {
			config.cacheDir = os.ExpandEnv("/home/${SUDO_USER}/placemat_data")
		} else {
			config.cacheDir = config.dataDir
		}
	}
	vm.LoadModules()
	r, err := vm.NewRuntime(config.force, config.graphic, config.runDir, config.dataDir, config.cacheDir, config.listenAddr)
	if err != nil {
		return err
	}

	spec, err := loadClusterFromFiles(yamls)
	if err != nil {
		return err
	}

	cluster, err := placemat.NewCluster(spec)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err = cluster.Setup(ctx, r)
	if ctx.Err() != nil {
		// Report the signal as an error, as well did.
		return context.Cause(ctx)
	}
	return err
}

func loadClusterFromFile(p string) (*types.ClusterSpec, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return types.Parse(bufio.NewReader(f))
}

func loadClusterFromFiles(args []string) (*types.ClusterSpec, error) {
	var cluster types.ClusterSpec
	for _, p := range args {
		c, err := loadClusterFromFile(p)
		if err != nil {
			return nil, err
		}

		cluster.Append(c)
	}
	return &cluster, nil
}
