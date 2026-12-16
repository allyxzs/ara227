.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara227-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara227 demo

grafico:
	./bin/ara227 grafico assets/grafico.svg

serve:
	./bin/ara227 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara227 grafico /tmp/ara227-grafico-check.svg
	diff assets/grafico.svg /tmp/ara227-grafico-check.svg
	./bin/ara227 demo > /dev/null
	./bin/ara227 auditar exemplo/comunicado-exemplo.json > /dev/null

clean:
	rm -f bin/.ara227-bin
