.PHONY: build run deploy install

build:
	go build -o talent-mapping .

run: build
	./talent-mapping

install: build
	@mkdir -p bin
	cp -f talent-mapping bin/
	@echo "Installed to bin/talent-mapping. Add to PATH: export PATH=\"\$$(pwd)/bin:\$$PATH\""

deploy:
	apps-platform app deploy
