FROM node:lts-alpine

WORKDIR /frontend

COPY . ./

RUN npm install

# exposing port 8080 for backend
EXPOSE 8080

RUN npm run build

CMD ["npm", "run", "dev"]