FROM golang:alpine

RUN apk add --no-cache just && adduser -D apicultor

USER apicultor

COPY --chown=apicultor go.mod justfile /home/apicultor/

RUN cd /home/apicultor && just install && rm go.mod justfile

ENV GOCACHE=/tmp/go-build

WORKDIR /app/test

CMD ["just", "test"]