.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1060-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1060 demo
grafico:
	./bin/ara1060 grafico assets/grafico.svg
serve:
	./bin/ara1060 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1060 grafico /tmp/ara1060-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1060-grafico-check.svg
	./bin/ara1060 demo > /dev/null
	./bin/ara1060 monitor exemplo/corredores.json > /dev/null
clean:
	rm -f bin/.ara1060-bin
