.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara593-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara593 demo

grafico:
	./bin/ara593 grafico assets/grafico.svg

serve:
	./bin/ara593 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara593 grafico /tmp/ara593-grafico-check.svg
	diff assets/grafico.svg /tmp/ara593-grafico-check.svg
	./bin/ara593 demo > /dev/null
	./bin/ara593 analisar exemplo/catalogo.json > /dev/null

clean:
	rm -f bin/.ara593-bin
