# NestJS backend (official Node.js image, LTS version, Alpine based)
FROM node:24-alpine

# Prisma needs openssl, which Alpine does not include
RUN apk add --no-cache openssl

# All following commands run inside /app
WORKDIR /app

# Copy only the dependency list first and install it.
# Docker caches this step, so it only re-runs when package*.json change.
COPY package*.json ./
RUN npm ci

# Copy the source code, generate the Prisma client and compile TypeScript into dist/
COPY . .
RUN npx prisma generate && npm run build

# Document which port the NestJS server listens on (just document!)
EXPOSE 3000

# Apply pending database migrations, then start the server.
# `exec` replaces the shell, so node runs as PID 1 and receives stop signals.
CMD ["sh", "-c", "npx prisma migrate deploy && exec node dist/main"]
