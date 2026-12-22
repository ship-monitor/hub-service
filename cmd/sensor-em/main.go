package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"path"
	"strconv"
	"sync"
	"time"

	"github.com/ship-monitor/hub-service/internal/logger"
	"github.com/ship-monitor/hub-service/pkg/sensor/driver"
	"go.uber.org/zap"
)

const DirectoryPermissions = 0750
const SensorFilePermissions = 0666

type EmulatorConf struct {
	Sensors     []string `json:"sensors"`
	SendTimeout string   `json:"sendTimeout"`
	DeviceDir   string   `json:"deviceDir"`
}

type SensorConf struct {
	ID          string
	SendTimeout time.Duration
	Dir         string
}

func printErr(err string) {
	fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
}

func main() {
	configFlag := flag.String("config", "sensor-em.json", "Specifies configuration file")

	flag.Parse()

	if *configFlag == "" {
		printErr("Empty config file path")
		os.Exit(1)
	}

	config, err := readConf(*configFlag)
	if err != nil {
		printErr("Read config: " + err.Error())
		os.Exit(1)
	}

	log, err := logger.New("SENSORS-EMULATOR", zap.WithCaller(false))
	if err != nil {
		printErr("Create logger: " + err.Error())
		os.Exit(1)
	}

	log.Info("Hi!")

	sendTimeout, err := time.ParseDuration(config.SendTimeout)
	if err != nil {
		printErr("Parse send timeout from config: " + err.Error())
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cancel()

	var wg sync.WaitGroup

	for _, sensor := range config.Sensors {
		wg.Add(1)
		go func(ctx context.Context, sensor SensorConf) {
			defer wg.Done()

			err := emulateSensor(ctx, log, sensor)
			if err != nil {
				log.Error("Emulate sensor", zap.Error(err), zap.String("sensor", sensor.ID))
				cancel()
			}
		}(ctx, SensorConf{
			ID:          sensor,
			SendTimeout: sendTimeout,
			Dir:         config.DeviceDir,
		})
	}

	wg.Wait()
	<-ctx.Done()
	log.Info("Bye!")
}

func readConf(filePath string) (*EmulatorConf, error) {
	filePath = path.Clean(filePath)

	data, err := os.ReadFile(path.Clean(filePath))
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", filePath, err)
	}

	var conf EmulatorConf

	err = json.Unmarshal(data, &conf)
	if err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &conf, nil
}

func emulateSensor(ctx context.Context, logger *zap.Logger, sensor SensorConf) error {
	deviceDir := path.Join(path.Clean(sensor.Dir), sensor.ID)

	err := os.MkdirAll(deviceDir, DirectoryPermissions)
	if err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	defer func() {
		logger.Info("Clearing", zap.String("sensor", sensor.ID))

		err := os.RemoveAll(deviceDir)
		if err != nil {
			logger.Error("Remove device dir on exit", zap.Error(err), zap.String("dir", deviceDir))
		}
	}()

	writeData := func(file, val string) error {
		file = path.Join(deviceDir, file)

		err = os.WriteFile(file, []byte(val), SensorFilePermissions)
		if err != nil {
			return fmt.Errorf("write file %q: %w", file, err)
		}

		return nil
	}

	err = errors.Join(
		writeData(driver.DataKeyManufacturer, "coldstat"),
		writeData(driver.DataKeyModel, "virtual-temp-sensor"),
		writeData(driver.DataKeyRevision, "r-1-191126"),
		writeData(driver.DataKeySoftware, "virt@v1.0.0"),
	)
	if err != nil {
		return fmt.Errorf("write sensor info: %w", err)
	}

	var (
		temperatureFile    = path.Join(deviceDir, driver.MetricKeyTemperature)
		batteryFile        = path.Join(deviceDir, driver.MetricKeyBatteryLevel)
		powerConnectedFile = path.Join(deviceDir, driver.MetricKeyPowerConnected)
	)

	for ctx.Err() == nil {
		var (
			temp           = temperature()
			batteryLevel   = batteryLevel()
			powerConnected = powerConnected()
		)

		err := os.WriteFile(temperatureFile, []byte(
			strconv.FormatFloat(temp, byte('f'), 3, 64),
		), SensorFilePermissions)
		if err != nil {
			return fmt.Errorf("write temperature: %w", err)
		}

		err = os.WriteFile(batteryFile, []byte(strconv.FormatUint(batteryLevel, 10)), SensorFilePermissions)
		if err != nil {
			return fmt.Errorf("write battery level: %w", err)
		}

		err = os.WriteFile(powerConnectedFile, []byte{byte(powerConnected)}, SensorFilePermissions)
		if err != nil {
			return fmt.Errorf("write power connected: %w", err)
		}

		time.Sleep(sensor.SendTimeout)
	}

	return nil
}

// temperature generate mock temperature value.
//
//nolint:mnd, gosec
func temperature() float64 {
	base := -16.5 + math.Sin(float64(time.Now().UnixNano())/1e9/60)

	return math.Round((base+rand.NormFloat64()*0.2)*10) / 10
}

//nolint:gosec,mnd
func batteryLevel() uint64 {
	if rand.Int()%2 == 0 {
		return 80
	}

	return 100
}

type PowerConnected byte

func powerConnected() PowerConnected {
	return PowerConnected('1')
}
