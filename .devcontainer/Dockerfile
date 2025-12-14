FROM golang:1.25-alpine

RUN apk add --no-cache \
    git \
    ca-certificates \
    bash \
    build-base \
    curl \
    vim

WORKDIR /workspace

# Installer gopls
RUN go install golang.org/x/tools/gopls@latest

# Installer delve
RUN go install github.com/go-delve/delve/cmd/dlv@latest

# Installer Air
RUN go install github.com/air-verse/air@latest

ENV PATH="/root/go/bin:${PATH}"

CMD ["sleep", "infinity"]
