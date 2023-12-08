FROM node:lts-alpine

WORKDIR /frontend

COPY . ./

# exposing port 8080 for backend
EXPOSE 8080

RUN npm install

RUN npm run build

CMD ["npm", "run", "dev"]