VERSION := `git describe --tags --always`
COMMIT := `git rev-parse HEAD`
BUILD_DATE := `date +%s`
run:
    go mod tidy
    go build \
        -ldflags "-X 'main.version={{ VERSION }}' -X 'main.commit={{ COMMIT }}' -X 'main.date={{ BUILD_DATE }}'" \
        -o ./.build/service-{{ VERSION }} \
        ./cmd/service/main.go
    ./.build/service-{{ VERSION }}

run-em:
    go mod tidy
    go build \
        -ldflags "-X 'main.version={{ VERSION }}' -X 'main.commit={{ COMMIT }}' -X 'main.date={{ BUILD_DATE }}'" \
        -o ./.build/sensor-em-{{ VERSION }} \
        ./cmd/sensor-em/main.go
    ./.build/sensor-em-{{ VERSION }}
