APP := intranet-drop

.PHONY: dev build release

dev:
	go run .

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(APP) .

# 先改 VERSION，再 make release。文件相对 git 没变会直接退出并提示。
release:
	@set -e; \
	if git status --porcelain | grep -vE '^( M|M |MM|\?\?) VERSION$$' | grep -q .; then \
		echo "working tree not clean; commit first"; exit 1; \
	fi; \
	cur=$$(tr -d ' \n' < VERSION); \
	echo "$$cur" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$$' || { echo "VERSION must be x.y.z"; exit 1; }; \
	if git cat-file -e HEAD:VERSION 2>/dev/null && [ "$$cur" = "$$(git show HEAD:VERSION | tr -d ' \n')" ]; then \
		echo "VERSION is still $$cur; edit VERSION first, then make release"; exit 1; \
	fi; \
	if git rev-parse -q --verify "refs/tags/v$$cur" >/dev/null; then \
		echo "tag v$$cur already exists"; exit 1; \
	fi; \
	git add VERSION; \
	git commit -m "chore: release v$$cur"; \
	git tag "v$$cur"; \
	git push origin HEAD; \
	git push origin "v$$cur"
