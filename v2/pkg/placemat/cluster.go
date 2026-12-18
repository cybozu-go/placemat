package placemat

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/cybozu-go/log"
	"github.com/cybozu-go/netutil"
	"golang.org/x/sync/errgroup"

	"github.com/cybozu-go/placemat/v2/pkg/dcnet"
	"github.com/cybozu-go/placemat/v2/pkg/types"
	"github.com/cybozu-go/placemat/v2/pkg/vm"
)

// Cluster represents the interface to setup virtual data center
type Cluster interface {
	// Setup configures and starts virtual data center
	Setup(ctx context.Context, r *vm.Runtime) error
}

type cluster struct {
	networkSpecs     []*types.NetworkSpec
	netNSSpecs       []*types.NetNSSpec
	deviceClassSpecs []*types.DeviceClassSpec
	nodeSpecs        []*types.NodeSpec
	imageSpecs       []*types.ImageSpec
	networks         []dcnet.Network
	netNss           []dcnet.NetNS
	nodes            []vm.Node
	vms              map[string]vm.VM
	networkMap       map[string]dcnet.Network
	nodeSpecMap      map[string]*types.NodeSpec
	nodeMap          map[string]vm.Node
}

// NewCluster creates a Cluster from spec.
func NewCluster(spec *types.ClusterSpec) (*cluster, error) {
	cluster := &cluster{
		networkSpecs:     spec.Networks,
		netNSSpecs:       spec.NetNSs,
		deviceClassSpecs: spec.DeviceClasses,
		nodeSpecs:        spec.Nodes,
		imageSpecs:       spec.Images,
		vms:              make(map[string]vm.VM),
		networkMap:       make(map[string]dcnet.Network),
		nodeSpecMap:      make(map[string]*types.NodeSpec),
		nodeMap:          make(map[string]vm.Node),
	}

	for _, node := range cluster.nodeSpecs {
		cluster.nodeSpecMap[node.Name] = node
	}

	return cluster, nil
}

func (c *cluster) Setup(ctx context.Context, r *vm.Runtime) error {
	defer c.cleanup()

	if r.Force {
		dcnet.CleanupNatRules()
		dcnet.CleanupAllLinks()
	}

	err := dcnet.CreateNatRules()
	if err != nil {
		return err
	}

	mtu, err := netutil.DetectMTU()
	if err != nil {
		return fmt.Errorf("failed to detect MTU: %w", err)
	}

	for _, spec := range c.networkSpecs {
		network, err := dcnet.NewNetwork(spec)
		if err != nil {
			return err
		}
		c.networks = append(c.networks, network)
		c.networkMap[spec.Name] = network

		if err := network.Setup(mtu, r.Force); err != nil {
			return fmt.Errorf("failed to create Network: %w", err)
		}
	}

	for _, spec := range c.nodeSpecs {
		node, err := vm.NewNode(spec, c.imageSpecs, c.deviceClassSpecs)
		if err != nil {
			return err
		}
		c.nodes = append(c.nodes, node)
		c.nodeMap[spec.Name] = node

		if err := node.Prepare(ctx, r.ImageCache); err != nil {
			return fmt.Errorf("failed to prepare Node: %w", err)
		}
	}

	nodeCh := make(chan vm.BMCInfo, len(c.nodeSpecs))

	var mu sync.Mutex

	// VMs and servers run in g, so that all of them are stopped when one of them fails.
	g, gctx := errgroup.WithContext(ctx)

	var setupGroup errgroup.Group
	for _, n := range c.nodes {
		setupGroup.Go(func() error {
			vm, serial, err := n.Setup(gctx, r, mtu, nodeCh)
			if err != nil {
				return err
			}
			mu.Lock()
			c.vms[serial] = vm
			mu.Unlock()
			return nil
		})
	}
	err = setupGroup.Wait()
	defer func() {
		for _, vm := range c.vms {
			vm.Cleanup()
		}
	}()
	if err != nil {
		return err
	}

	bmcServer := vm.NewBMCServer(c.vms, c.networks, nodeCh)
	g.Go(func() error {
		return bmcServer.Start(gctx)
	})

	for _, spec := range c.netNSSpecs {
		netNs, err := dcnet.NewNetNS(spec)
		if err != nil {
			return err
		}
		c.netNss = append(c.netNss, netNs)

		g.Go(func() error {
			return netNs.Setup(gctx, mtu, r.Force)
		})
	}

	for _, vm := range c.vms {
		g.Go(func() error {
			if err := vm.Wait(); err != nil {
				return err
			}
			if gctx.Err() == nil {
				return fmt.Errorf("QEMU process exited unexpectedly")
			}
			return nil
		})
	}

	addr, err := net.ResolveTCPAddr("tcp", r.ListenAddr)
	if err != nil {
		log.Error("failed to resolve TCP address", map[string]any{
			log.FnError: err,
			"address":   r.ListenAddr,
		})
	}
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		log.Error("failed to listen TCP address", map[string]any{
			log.FnError: err,
			"address":   r.ListenAddr,
		})
	}
	apiServer := newAPIServer(c, r)
	g.Go(func() error {
		return apiServer.start(gctx, listener)
	})

	return g.Wait()
}

func (c *cluster) cleanup() {
	dcnet.CleanupNatRules()

	for _, n := range c.networks {
		n.Cleanup()
	}

	for _, n := range c.nodes {
		n.Cleanup()
	}

	for _, n := range c.netNss {
		n.Cleanup()
	}

	for _, vm := range c.vms {
		vm.Cleanup()
	}
}
