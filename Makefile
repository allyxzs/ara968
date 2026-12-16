.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara968-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara968 demo

grafico:
	./bin/ara968 grafico assets/grafico.svg

serve:
	./bin/ara968 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara968 grafico /tmp/ara968-grafico-check.svg
	diff assets/grafico.svg /tmp/ara968-grafico-check.svg
	./bin/ara968 demo > /dev/null
	./bin/ara968 monitorar exemplo/boias.json > /dev/null

clean:
	rm -f bin/.ara968-bin
