.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1704-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1704 demo
grafico:
	./bin/ara1704 grafico assets/grafico.svg
serve:
	./bin/ara1704 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1704 grafico /tmp/ara1704-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1704-grafico-check.svg
	./bin/ara1704 demo > /dev/null
	./bin/ara1704 pace exemplo/corrida.json > /dev/null
clean:
	rm -f bin/.ara1704-bin
