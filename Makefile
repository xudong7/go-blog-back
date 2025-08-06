docker-up:
	@docker-compose up --build -d

docker-down:
	@docker-compose down

tidy:
	@go mod tidy

dev:
	@air -c .air.toml

clean:
	@rm -rf ./tmp
	@rm -rf ./logs
	@rm -rf ./bin
	@rm -rf ./vendor