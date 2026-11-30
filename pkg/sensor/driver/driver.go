package driver

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Metric struct {
	Value     float64
	Timestamp time.Time
}

type Driver struct {
	dir string
}

func New(deviceID uuid.UUID) (*Driver, error) {
	devDir := path.Join(".devices", deviceID.String())

	_, err := os.ReadDir(devDir)
	if err != nil {
		return nil, fmt.Errorf("open device: %w", err)
	}

	return &Driver{
		dir: devDir,
	}, nil
}

var ErrUnknownMetric = errors.New("unknown metric")

func (d *Driver) Read(ctx context.Context, metric string) (*Metric, error) {
	data, err := os.ReadFile(path.Clean(path.Join(d.dir, metric)))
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

func (d *Driver) ReadTemperature(ctx context.Context) (*Metric, error) {
	return d.Read(ctx, "temperature")
}

// temperature generate mock temperature value.
//
//nolint:mnd, gosec
func temperature() float64 {
	base := -16.5 + math.Sin(float64(time.Now().UnixNano())/1e9/60)*0.6

	return math.Round((base+rand.NormFloat64()*0.2)*10) / 10
}
func (d *Driver) ReadString(key string) (string, error) {
	data, err := os.ReadFile(path.Clean(path.Join(d.dir, key)))
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	return string(data), nil
}

func (d *Driver) Manufacturer() (string, error) {
	return d.ReadString("manufacturer")
}
func (d *Driver) Software() (string, error) {
	return d.ReadString("software")
}
func (d *Driver) Revision() (string, error) {
	return d.ReadString("revision")
}
func (d *Driver) Model() (string, error) {
	return d.ReadString("model")
}
