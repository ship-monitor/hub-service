package driver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const deviceDir = "/var/run/coldstat/sensors"

type DeviceID = uuid.UUID

type Driver struct {
	dir string
}

type DriverOption func(*Driver)

func WithDir(dir string) DriverOption {
	return func(d *Driver) {
		d.dir = dir
	}
}

func New(opts ...DriverOption) (*Driver, error) {
	driver := Driver{
		dir: deviceDir,
	}

	for _, o := range opts {
		o(&driver)
	}

	return &driver, nil
}

type Metric struct {
	Value     float64
	Timestamp time.Time
}

type Device struct {
	dir string
}

func (d *Driver) List() ([]DeviceID, error) {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return nil, fmt.Errorf("read dir: %w", err)
	}

	devices := make([]DeviceID, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		sensorID, err := uuid.Parse(e.Name())
		if err != nil {
			return nil, fmt.Errorf("invalid sensor id: %w", err)
		}

		devices = append(devices, sensorID)
	}

	return devices, nil
}

func (d *Driver) GetDevice(id DeviceID) (*Device, error) {
	devDir := path.Join(d.dir, id.String())

	_, err := os.ReadDir(devDir)
	if err != nil {
		return nil, fmt.Errorf("open device: %w", err)
	}

	return &Device{
		dir: devDir,
	}, nil
}

var ErrUnknownMetric = errors.New("unknown metric")

func (d *Device) Read(ctx context.Context, metric string) (*Metric, error) {
	filepath := path.Join(d.dir, metric)

	data, err := os.ReadFile(path.Clean(filepath))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	value, err := strconv.ParseFloat(string(data), 64)
	if err != nil {
		return nil, fmt.Errorf("parse value: %w", err)
	}

	return &Metric{
		Value:     value,
		Timestamp: time.Now(),
	}, nil
}

func (d *Device) ReadTemperature(ctx context.Context) (*Metric, error) {
	return d.Read(ctx, MetricKeyTemperature)
}

func (d *Device) ReadString(key string) (string, error) {
	data, err := os.ReadFile(path.Clean(path.Join(d.dir, key)))
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	return string(data), nil
}

func (d *Device) Manufacturer() (string, error) {
	return d.ReadString(DataKeyManufacturer)
}
func (d *Device) Software() (string, error) {
	return d.ReadString(DataKeySoftware)
}
func (d *Device) Revision() (string, error) {
	return d.ReadString(DataKeyRevision)
}
func (d *Device) Model() (string, error) {
	return d.ReadString(DataKeyModel)
}

// Keys for receiving data.
const (
	DataKeyManufacturer = "manufacturer"
	DataKeySoftware     = "software"
	DataKeyRevision     = "revision"
	DataKeyModel        = "model"
)

// Keys for metrics receive.
const (
	MetricKeyTemperature    = "temperature"
	MetricKeyBatteryLevel   = "battery-level"
	MetricKeyPowerConnected = "power-connected"
)
