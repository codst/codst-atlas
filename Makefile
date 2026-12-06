.PHONY: build serve

build:
	go run ./cmd/atlas build
	npx -y pagefind --site public

serve:
	ATLAS_BASE_URL=http://localhost:8000 go run ./cmd/atlas build
	npx -y pagefind --site public
	python3 -m http.server 8000 --directory public
