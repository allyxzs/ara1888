.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1888-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1888 demo

grafico:
	./bin/ara1888 grafico > assets/grafico.svg

serve:
	./bin/ara1888 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1888 grafico > /tmp/ara1888-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1888-grafico-check.svg
	./bin/ara1888 demo > /dev/null
	./bin/ara1888 guide exemplo/conta.json > /dev/null

clean:
	rm -rf target node_modules dist __pycache__ tools/__pycache__ bin/.ara1888-bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true
