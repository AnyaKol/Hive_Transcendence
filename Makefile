# ---------- VARIABLES ------------------------------------------------------- #
NAME = transcendence
COMPOSE = docker compose
COMPOSE_FILE = docker/docker-compose.yml
COMPOSE_CMD = $(COMPOSE) -f $(COMPOSE_FILE)

# Environment file read by docker compose (lives next to the compose file)
ENV_FILE = docker/.env
ENV_EXAMPLE = docker/.env.example

# ---------- RULES ----------------------------------------------------------- #
all: up

# Stop early with a clear message if the .env file is missing (e.g. fresh clone)
check-env:
	@if [ ! -f $(ENV_FILE) ]; then \
		echo "Error: $(ENV_FILE) not found."; \
		echo "Create it with: cp $(ENV_EXAMPLE) $(ENV_FILE)  (then fill in the values)"; \
		exit 1; \
	fi

# Build images without starting containers.
build: check-env
	$(COMPOSE_CMD) build

# Build images (if needed) and start containers in the background.
up: check-env
	$(COMPOSE_CMD) up --build -d

# Stop and remove containers + networks; volumes and images are kept.
down:
	$(COMPOSE_CMD) down

# Stop and remove containers + networks, and delete the project images.
# Named volumes (database data, files) are kept.
clean:
	$(COMPOSE_CMD) down --rmi all

# Full clean: also delete the named volumes (-v), i.e. ALL stored data.
fclean:
	$(COMPOSE_CMD) down --rmi all -v

# Rebuild everything from scratch
re: fclean all

# ---------- EXTRAS ---------------------------------------------------------- #
.PHONY: all check-env build up down clean fclean re
