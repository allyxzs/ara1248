.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1248-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1248 demo
grafico:
	./bin/ara1248 grafico assets/grafico.svg
serve:
	./bin/ara1248 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1248 grafico /tmp/ara1248-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1248-grafico-check.svg
	./bin/ara1248 demo > /dev/null
	./bin/ara1248 plan exemplo/fornecedores.json > /dev/null
clean:
	rm -f bin/.ara1248-bin
