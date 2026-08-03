# DevContainer base image for Project-T.
# Phase 1: Ubuntu 24.04 with basic tools. Buf and uv are installed via postCreateCommand.
# Docker is NOT included — it is added in Phase 15 when container builds are needed.
FROM mcr.microsoft.com/devcontainers/base:ubuntu-24.04

# Install base packages
RUN apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get -y install --no-install-recommends \
        build-essential \
        ca-certificates \
        curl \
        git \
        jq \
        less \
        make \
        protobuf-compiler \
        unzip \
        vim \
        zsh \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

# Install buf
RUN curl -sSL "https://github.com/bufbuild/buf/releases/latest/download/buf-Linux-x86_64" \
        -o /usr/local/bin/buf \
    && chmod +x /usr/local/bin/buf

# Install uv
RUN curl -LsSf https://astral.sh/uv/install.sh | sh \
    && ln -s /home/vscode/.local/bin/uv /usr/local/bin/uv \
    && ln -s /home/vscode/.local/bin/uvx /usr/local/bin/uvx

# Install go-task
RUN curl -sSL "https://github.com/go-task/task/releases/latest/download/task_linux_amd64.tar.gz" \
        | tar -xz -C /usr/local/bin task

USER vscode
WORKDIR /workspaces/project-t
