FROM node:20-alpine AS deps

WORKDIR /src/apps/web
COPY apps/web/package*.json ./
RUN npm install

FROM node:20-alpine AS build

WORKDIR /src/apps/web
ARG NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
COPY --from=deps /src/apps/web/node_modules ./node_modules
COPY apps/web ./
RUN npm run build

FROM node:20-alpine AS runtime

WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /src/apps/web/.next/standalone ./
COPY --from=build /src/apps/web/.next/static ./.next/static
COPY --from=build /src/apps/web/public ./public

EXPOSE 3000
CMD ["node", "server.js"]
