.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2016-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2016 demo
grafico:
	./bin/ara2016 grafico assets/grafico.svg
serve:
	./bin/ara2016 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2016 grafico /tmp/ara2016-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2016-grafico-check.svg
	./bin/ara2016 demo > /dev/null
	./bin/ara2016 scenarios exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2016-bin
