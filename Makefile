.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara184-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara184 demo

grafico:
	./bin/ara184 grafico assets/grafico.svg

serve:
	./bin/ara184 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara184 grafico /tmp/ara184-grafico-check.svg
	diff assets/grafico.svg /tmp/ara184-grafico-check.svg
	./bin/ara184 demo > /dev/null
	./bin/ara184 analisar exemplo/carro-exemplo.json > /dev/null

clean:
	rm -f bin/.ara184-bin
