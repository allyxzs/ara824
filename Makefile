.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara824-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara824 demo

grafico:
	./bin/ara824 grafico assets/grafico.svg

serve:
	./bin/ara824 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara824 grafico /tmp/ara824-grafico-check.svg
	diff assets/grafico.svg /tmp/ara824-grafico-check.svg
	./bin/ara824 demo > /dev/null

clean:
	rm -f bin/.ara824-bin
