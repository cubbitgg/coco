FROM debian:bookworm-slim

# Set timezone
ARG TZ=Europe/Rome
ENV TZ=${TZ}

# Core tools
RUN apt-get update && apt-get install -y --no-install-recommends \
    less \
    git \
    sudo \
    zsh \
    man-db \
    jq \
    vim \
    curl \
    wget \
    ca-certificates \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

# Node.js LTS (required for Claude Code)
#RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
#    && apt-get install -y nodejs \
#    && rm -rf /var/lib/apt/lists/*

# Create non-root user (UID/GID configurable at build time)
ARG USER_NAME=agent
ARG USER_UID=1000
ARG USER_GID=1000

# npm global dir accessible by non-root user
#RUN mkdir -p /usr/local/share/npm-global && \
#    chown -R ${USER_UID}:${USER_GID} /usr/local/share/npm-global

# Workspace
RUN mkdir -p /workspace && chown -R ${USER_UID}:${USER_GID} /workspace
RUN groupadd -g ${USER_GID} ${USER_NAME} 2>/dev/null || true && \
    useradd -m -u ${USER_UID} -g ${USER_GID} -s /bin/zsh ${USER_NAME}

USER ${USER_NAME}

WORKDIR /workspace

ENV NPM_CONFIG_PREFIX=/usr/local/share/npm-global
ENV PATH=$PATH:/usr/local/share/npm-global/bin
ENV SHELL=/bin/zsh
ENV EDITOR=vim
ENV VISUAL=vim

# Oh-my-zsh with useful plugins
ARG ZSH_IN_DOCKER_VERSION=1.2.0
RUN sh -c "$(wget -O- https://github.com/deluan/zsh-in-docker/releases/download/v${ZSH_IN_DOCKER_VERSION}/zsh-in-docker.sh)" -- \
    -t "" \
    -p git \
    -p https://github.com/zsh-users/zsh-autosuggestions \
    -p https://github.com/zsh-users/zsh-syntax-highlighting \
    -x

# Install Claude Code binary, relocate it so ~/.claude bind-mount cannot shadow it
USER root
RUN su - ${USER_NAME} -c "curl -fsSL https://claude.ai/install.sh | bash" \
    && cp "/home/${USER_NAME}/.local/bin/claude" /usr/local/bin/claude \
    && chmod 0755 /usr/local/bin/claude \
    && rm -rf "/home/${USER_NAME}/.claude" "/home/${USER_NAME}/.local/bin/claude"
USER ${USER_NAME}

CMD ["/bin/zsh"]
