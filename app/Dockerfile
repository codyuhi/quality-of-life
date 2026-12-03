# Build stage
FROM node:26-alpine AS build-stage
WORKDIR /app
COPY package.json yarn.lock ./
RUN npm install -g yarn@1.22.22 && yarn install --frozen-lockfile
COPY . .
RUN yarn build

# Production stage
FROM nginxinc/nginx-unprivileged:1.31-alpine AS production-stage
COPY --from=build-stage /app/build /usr/share/nginx/html
EXPOSE 8080
CMD ["nginx", "-g", "daemon off;"]
