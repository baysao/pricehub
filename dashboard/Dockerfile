# dashboard production image. Build context is the REPO ROOT (not dashboard/):
# the prebuild step generates tokens from ../design-tokens.json.
FROM node:22-alpine AS build
WORKDIR /app/dashboard
COPY dashboard/package.json dashboard/package-lock.json ./
RUN npm ci
COPY design-tokens.json /app/design-tokens.json
COPY dashboard/ ./
RUN npm run build && npm prune --omit=dev

FROM node:22-alpine
ENV NODE_ENV=production PORT=3000
WORKDIR /app/dashboard
COPY --from=build /app/dashboard/package.json ./
COPY --from=build /app/dashboard/next.config.mjs ./
COPY --from=build /app/dashboard/node_modules ./node_modules
COPY --from=build /app/dashboard/.next ./.next
USER node
EXPOSE 3000
CMD ["node_modules/.bin/next", "start", "-p", "3000"]
