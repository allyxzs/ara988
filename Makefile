# ARA 988 — Arqueologia Digital
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara988-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara988 demo

grafico:
	./bin/ara988 grafico assets/grafico.svg

serve:
	./bin/ara988 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara988 grafico /tmp/ara988-grafico-check.svg
	diff assets/grafico.svg /tmp/ara988-grafico-check.svg
	./bin/ara988 demo > /dev/null
	./bin/ara988 escavar exemplo/sitio.json > /dev/null

clean:
	rm -f bin/.ara988-bin
