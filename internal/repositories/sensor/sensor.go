package sensor

import (
	"context"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/ship-monitor/hub-service/internal/config"
	"github.com/ship-monitor/hub-service/internal/types"
	"github.com/ship-monitor/hub-service/pkg/sensor/driver"
	"go.uber.org/zap"
)

//nolint:gochecknoglobals
var sensors = []types.Sensor{
	{
		ID:           uuid.New(),
		Name:         "coldstat-sensor-1",
		Manufacturer: "coldstat",
		Model:        "virtual-temp-sensor",
		Revision:     "r-1-191126",
		Software:     "virt@v1.0.0",
	},
	{
		ID:           uuid.New(),
		Name:         "coldstat-sensor-2",
		Manufacturer: "coldstat",
		Model:        "virtual-temp-sensor",
		Revision:     "r-1-191126",
		Software:     "virt@v1.0.0",
	},
}

type Repo struct {
	logger *zap.Logger
	config *config.Config
}

func New(
	logger *zap.Logger,
	config *config.Config,
) *Repo {
	return &Repo{
		logger: logger.Named("Repositories.Sensor"),
		config: config,
	}
}

func (r *Repo) GetSensors(ctx context.Context) ([]types.Sensor, error) {
	entries, err := os.ReadDir(r.config.DeviceDir)
	if err != nil {
		return nil, fmt.Errorf("read entries: %w", err)
	}

	sensors := make([]types.Sensor, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		dev, err := r.ReadInfo(ctx, e.Name())
		if err != nil {
			return nil, fmt.Errorf("read sensor: %w", err)
		}

		sensors = append(sensors, *dev)
	}

	return sensors, nil
}
func (r *Repo) ReadInfo(ctx context.Context, id string) (*types.Sensor, error) {
	sensorID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid sensor id: %w", err)
	}

	sDriver, err := driver.New(sensorID)
	if err != nil {
		return nil, fmt.Errorf("new driver: %w", err)
	}

	var sensor types.Sensor

	sensor.ID = sensorID

	sensor.Manufacturer, err = sDriver.Manufacturer()
	if err != nil {
		return nil, fmt.Errorf("get manufacturer: %w", err)
	}

	sensor.Model, err = sDriver.Model()
	if err != nil {
		return nil, fmt.Errorf("get model: %w", err)
	}

	sensor.Revision, err = sDriver.Revision()
	if err != nil {
		return nil, fmt.Errorf("get revision: %w", err)
	}

	sensor.Software, err = sDriver.Software()
	if err != nil {
		return nil, fmt.Errorf("get software: %w", err)
	}

	sensor.Name = "Sensor " + id

	return &sensor, nil
}
