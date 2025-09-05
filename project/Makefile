
SALUD_BINARY=saludApp

## up: inicia todos los contenedores
up:
	@echo "Inicindo imagenes docker.."
	docker compose up -d --build
	@echo "Imagenes Docker iniciadas!"

# Generando ejecutables de todos los servicios 
up_build: build_salud
	@echo "Deteniendo imagenes docker... "
	docker compose down
	@echo "Construyendo y reiniciando imagenes docker"
	docker compose up --build -d 
	@echo "Imagnes docker construidas y en servicio!"

# Deteniendo y liberando recursos de servicios 
down:
	@echo "Detenidendo docker compose"
	docker compose down
	@echo "Hecho!"

build_salud:
	@echo "Generando binario de servicio Salud"
	cd ../back-end/salud-service/ && env GOOS=linux CGO_ENABLED=0 go build -o ${SALUD_BINARY} ./cmd/api
	@echo "Hecho!"

