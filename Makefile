.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara132-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara132 demo

grafico:
	./bin/ara132 grafico assets/grafico.svg

serve:
	./bin/ara132 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara132 grafico /tmp/ara132-grafico-check.svg
	diff assets/grafico.svg /tmp/ara132-grafico-check.svg
	./bin/ara132 demo > /dev/null
	./bin/ara132 analisar exemplo/mapa.json > /dev/null

clean:
	rm -f bin/.ara132-bin
