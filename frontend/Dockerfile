# Stage 1: Build
FROM node:20-alpine AS builder

WORKDIR /app
COPY package*.json ./
RUN npm install

COPY . .
RUN npm run build

# Stage 2: Production Setup (Nginx)
FROM nginx:alpine AS production

COPY --from=builder /app/dist /usr/share/nginx/html
# Copy custom Nginx configuration if needed, using default for now

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]

# Stage 3: Development Setup
FROM node:20-alpine AS development

WORKDIR /app
COPY package*.json ./
RUN npm install

COPY . .
EXPOSE 3000
CMD ["npm", "run", "dev"]
