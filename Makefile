.PHONY: web build run clean

web:
	cd cmd/neptune-charge/web && pnpm install && pnpm build

build: web
	go build -o neptune-charge ./cmd/neptune-charge

run: build
	./neptune-charge

clean:
	rm -rf cmd/neptune-charge/web/dist neptune-charge
