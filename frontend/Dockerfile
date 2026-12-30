# Extra root CAs; docker-compose replaces this empty stage with ../certs
FROM scratch AS certs

FROM node:20-alpine AS base
COPY --from=certs / /tmp/certs/
RUN touch /etc/extra-ca.pem; for c in /tmp/certs/*.crt; do if [ -f "$c" ]; then cat "$c" >> /etc/extra-ca.pem; fi; done
ENV NODE_EXTRA_CA_CERTS=/etc/extra-ca.pem

FROM base AS builder

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

RUN npm run build

FROM base

WORKDIR /app

RUN npm install -g serve

COPY --from=builder /app/build ./build

EXPOSE 3000

CMD ["serve", "-s", "build", "-l", "3000"]
