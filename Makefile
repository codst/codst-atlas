.PHONY: build serve

build:
	go run ./cmd/atlas build
	npx -y pagefind --site public

serve: build
	python3 -m http.server 8000 --directory public
