.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1664-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1664 demo
grafico:
	./bin/ara1664 grafico assets/grafico.svg
serve:
	./bin/ara1664 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1664 grafico assets/.grafico-check.svg
	diff assets/grafico.svg assets/.grafico-check.svg
	rm -f assets/.grafico-check.svg
	./bin/ara1664 demo > /dev/null
	./bin/ara1664 analyze exemplo/input.json > /dev/null
clean:
	rm -f bin/.ara1664-bin assets/.grafico-check.svg
