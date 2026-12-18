package virtualbmc

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"sync/atomic"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stmcginnis/gofish"
	"github.com/stmcginnis/gofish/schemas"
	"golang.org/x/sync/errgroup"
)

var _ = Describe("Virtual BMC", func() {
	It("should turn on and off Machine power via ipmi v2.0", func() {
		serverAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", "127.0.0.1", 9623))
		Expect(err).NotTo(HaveOccurred())
		conn, err := net.ListenUDP("udp", serverAddr)
		Expect(err).NotTo(HaveOccurred())

		machine := &MachineMock{status: PowerStatusOff}
		ctx, cancel := context.WithCancel(context.Background())
		var g errgroup.Group
		DeferCleanup(func() {
			cancel()
			_ = g.Wait()
		})
		g.Go(func() error {
			return StartIPMIServer(ctx, conn, machine)
		})

		Eventually(func() error {
			// Power State
			ipmipower := exec.CommandContext(context.Background(),
				"ipmipower", "--stat", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err := ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: off\n" {
				return fmt.Errorf("ipmipowert stat reponse is not 127.0.0.1: off, actual is: %s", string(output))
			}

			// Power On
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--on", "--wait-until-on", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: ok\n" {
				return fmt.Errorf("ipmipowert on reponse is not 127.0.0.1: ok, actual is: %s", string(output))
			}

			// Power State
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--stat", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: on\n" {
				return fmt.Errorf("ipmipowert stat reponse is not 127.0.0.1: on, actual is: %s", string(output))
			}

			// Power Reset
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--reset", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: ok\n" {
				return fmt.Errorf("ipmipowert reset reponse is not 127.0.0.1: ok, actual is: %s", string(output))
			}

			// Power State
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--stat", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: on\n" {
				return fmt.Errorf("ipmipowert stat reponse is not 127.0.0.1: on, actual is: %s", string(output))
			}

			// Power Off
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--off", "--wait-until-off", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: ok\n" {
				return fmt.Errorf("ipmipowert off reponse is not 127.0.0.1: ok, actual is: %s", string(output))
			}

			// Power State
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--stat", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: off\n" {
				return fmt.Errorf("ipmipowert stat reponse is not 127.0.0.1: off, actual is: %s", string(output))
			}

			// Power On again to test soft shutdown
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--on", "--wait-until-on", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: ok\n" {
				return fmt.Errorf("ipmipower on response is not 127.0.0.1: ok, actual is: %s", string(output))
			}

			// Power Soft (graceful shutdown)
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--soft", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: ok\n" {
				return fmt.Errorf("ipmipower soft response is not 127.0.0.1: ok, actual is: %s", string(output))
			}

			// Power State
			ipmipower = exec.CommandContext(context.Background(),
				"ipmipower", "--stat", "-u", "cybozu", "-p", "cybozu", "-h", "127.0.0.1:9623", "-D", "LAN_2_0")
			output, err = ipmipower.Output()
			if err != nil {
				return err
			}
			if string(output) != "127.0.0.1: off\n" {
				return fmt.Errorf("ipmipower stat response is not 127.0.0.1: off, actual is: %s", string(output))
			}

			return nil
		}).Should(Succeed())

		// Ensure that power soft went through PowerDown, not the hard-off path.
		Expect(machine.powerDownCount.Load()).To(BeNumerically(">", 0))
	})

	It("should turn on and off Machine power via redfish", func() {
		addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", "127.0.0.1", 9443))
		Expect(err).NotTo(HaveOccurred())
		listener, err := net.ListenTCP("tcp", addr)
		Expect(err).NotTo(HaveOccurred())

		ctx, cancel := context.WithCancel(context.Background())
		var g errgroup.Group
		DeferCleanup(func() {
			cancel()
			_ = g.Wait()
		})
		g.Go(func() error {
			return StartRedfishServer(ctx, listener, &MachineMock{status: PowerStatusOff})
		})

		By("Retrieving a ComputerSystem resource and manipulate it")

		Eventually(func() error {
			config := gofish.ClientConfig{
				Endpoint:  "https://127.0.0.1:9443",
				Username:  "cybozu",
				Password:  "cybozu",
				BasicAuth: true,
				Insecure:  true,
			}
			c, err := gofish.Connect(config)
			if err != nil {
				return err
			}
			defer c.Logout()

			system, err := getComputerSystem(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is Off
			if system.PowerState != schemas.OffPowerState {
				return fmt.Errorf("powerState is not Off, actual: %s", system.PowerState)
			}

			// Power On
			taskMonitor, err := system.Reset(schemas.OnResetType)
			if err != nil {
				return err
			}
			if taskMonitor != nil {
				_, err := schemas.WaitForTaskMonitor(context.Background(), c, 0, taskMonitor, nil)
				if err != nil {
					return err
				}
			}

			system, err = getComputerSystem(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is On
			if system.PowerState != schemas.OnPowerState {
				return fmt.Errorf("powerState is not On, actual: %s", system.PowerState)
			}

			// Force Restart
			taskMonitor, err = system.Reset(schemas.ForceRestartResetType)
			if err != nil {
				return err
			}
			if taskMonitor != nil {
				_, err := schemas.WaitForTaskMonitor(context.Background(), c, 0, taskMonitor, nil)
				if err != nil {
					return err
				}
			}

			system, err = getComputerSystem(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is On
			if system.PowerState != schemas.OnPowerState {
				return fmt.Errorf("powerState is not On, actual: %s", system.PowerState)
			}

			// Graceful Shutdown
			taskMonitor, err = system.Reset(schemas.GracefulShutdownResetType)
			if err != nil {
				return err
			}
			if taskMonitor != nil {
				_, err := schemas.WaitForTaskMonitor(context.Background(), c, 0, taskMonitor, nil)
				if err != nil {
					return err
				}
			}

			system, err = getComputerSystem(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is Off
			if system.PowerState != schemas.OffPowerState {
				return fmt.Errorf("powerState is not Off, actual: %s", system.PowerState)
			}

			return nil
		}).Should(Succeed())

		By("Retrieving a Chassis resource and manipulate it")

		Eventually(func() error {
			config := gofish.ClientConfig{
				Endpoint:  "https://127.0.0.1:9443",
				Username:  "cybozu",
				Password:  "cybozu",
				BasicAuth: true,
				Insecure:  true,
			}
			c, err := gofish.Connect(config)
			if err != nil {
				return err
			}
			defer c.Logout()

			chassis, err := getChassis(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is Off
			if chassis.PowerState != schemas.OffPowerState {
				return fmt.Errorf("powerState is not Off, actual: %s", chassis.PowerState)
			}

			// Power On
			taskMonitor, err := chassis.Reset(schemas.OnResetType)
			if err != nil {
				return err
			}
			if taskMonitor != nil {
				_, err := schemas.WaitForTaskMonitor(context.Background(), c, 0, taskMonitor, nil)
				if err != nil {
					return err
				}
			}

			chassis, err = getChassis(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is On
			if chassis.PowerState != schemas.OnPowerState {
				return fmt.Errorf("powerState is not On, actual: %s", chassis.PowerState)
			}

			// Force Off
			taskMonitor, err = chassis.Reset(schemas.ForceOffResetType)
			if err != nil {
				return err
			}
			if taskMonitor != nil {
				_, err := schemas.WaitForTaskMonitor(context.Background(), c, 0, taskMonitor, nil)
				if err != nil {
					return err
				}
			}

			chassis, err = getChassis(c.Service)
			if err != nil {
				return err
			}

			// Check if the powerState is Off
			if chassis.PowerState != schemas.OffPowerState {
				return fmt.Errorf("powerState is not Off, actual: %s", chassis.PowerState)
			}

			return nil
		}).Should(Succeed())
	})
})

func getComputerSystem(service *gofish.Service) (*schemas.ComputerSystem, error) {
	systems, err := service.Systems()
	if err != nil {
		return nil, err
	}

	// Check if the collection contains 1 computer system
	if len(systems) != 1 {
		return nil, fmt.Errorf("computer Systems length should be 1, actual: %d", len(systems))
	}

	return systems[0], nil
}

func getChassis(service *gofish.Service) (*schemas.Chassis, error) {
	chassisCollection, err := service.Chassis()
	if err != nil {
		return nil, err
	}

	// Check if the collection contains 1 computer system
	if len(chassisCollection) != 1 {
		return nil, fmt.Errorf("chassis collection length should be 1, actual: %d", len(chassisCollection))
	}

	return chassisCollection[0], nil
}

type MachineMock struct {
	status         PowerStatus
	powerDownCount atomic.Int32
}

func (v *MachineMock) PowerStatus() (PowerStatus, error) {
	return v.status, nil
}

func (v *MachineMock) PowerOn() error {
	v.status = PowerStatusOn
	return nil
}

func (v *MachineMock) PowerOff() error {
	v.status = PowerStatusOff
	return nil
}

func (v *MachineMock) PowerDown() error {
	v.powerDownCount.Add(1)
	v.status = PowerStatusOff
	return nil
}
