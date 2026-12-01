FROM node:22-bookworm-slim
WORKDIR /workspace
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
CMD ["npm", "run", "serve", "--", "--host", "0.0.0.0", "--port", "8080"]
