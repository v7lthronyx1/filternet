#!/usr/bin/env bash
set -euo pipefail

REPO_ZIP="https://github.com/v7lthronyx1/filternet/archive/refs/heads/main.zip"
VENV_DIR="${HOME}/.local/share/filternet/venv"
BIN_DIR="${HOME}/.local/bin"

printf "\n  FilterNet v3.2.0 — V7lthronyx Cross-Platform Installer\n\n"

IS_TERMUX=0
if [ -n "${PREFIX:-}" ] && [[ "${PREFIX}" == *"com.termux"* ]]; then
    IS_TERMUX=1
    if ! command -v python3 >/dev/null 2>&1; then
        pkg update -y && pkg install -y python
    fi
    VENV_DIR="${PREFIX}/share/filternet-venv"
    BIN_DIR="${PREFIX}/bin"
fi

if ! command -v python3 >/dev/null 2>&1; then
    if [ "$(id -u)" -eq 0 ] && command -v apt-get >/dev/null 2>&1; then
        apt-get update -qq && apt-get install -y -qq python3 python3-venv python3-pip
    else
        printf "  Error: python3 (>= 3.9) is required. Install Python 3 and retry.\n" >&2
        exit 1
    fi
fi

mkdir -p "${VENV_DIR}" "${BIN_DIR}"

if ! python3 -m venv "${VENV_DIR}" >/dev/null 2>&1; then
    if [ "$(id -u)" -eq 0 ] && command -v apt-get >/dev/null 2>&1; then
        apt-get install -y -qq python3-venv python3-pip
        python3 -m venv "${VENV_DIR}"
    else
        printf "  Error: python3-venv is unavailable. Install python3-venv or use pipx.\n" >&2
        exit 1
    fi
fi

"${VENV_DIR}/bin/python" -m pip install --upgrade pip >/dev/null 2>&1 || true

if command -v git >/dev/null 2>&1; then
    "${VENV_DIR}/bin/pip" install --upgrade "git+https://github.com/v7lthronyx1/filternet.git"
else
    "${VENV_DIR}/bin/pip" install --upgrade "${REPO_ZIP}"
fi

ln -sf "${VENV_DIR}/bin/filternet" "${BIN_DIR}/filternet"

DESKTOP_OK=0
if [ "${IS_TERMUX}" -eq 0 ] && command -v curl >/dev/null 2>&1; then
    OS_RAW="$(uname -s | tr '[:upper:]' '[:lower:]')"
    ARCH_RAW="$(uname -m)"
    OS_TAG=""
    ARCH_TAG=""
    case "${OS_RAW}" in
        linux*) OS_TAG="linux" ;;
        darwin*) OS_TAG="macos" ;;
    esac
    case "${ARCH_RAW}" in
        x86_64|amd64) ARCH_TAG="amd64" ;;
        arm64|aarch64) ARCH_TAG="arm64" ;;
    esac
    if [ -n "${OS_TAG}" ] && [ -n "${ARCH_TAG}" ]; then
        DL_URL="https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-${OS_TAG}-${ARCH_TAG}"
        if curl -fsSL --max-time 60 "${DL_URL}" -o "${BIN_DIR}/filternet-desktop.tmp"; then
            mv -f "${BIN_DIR}/filternet-desktop.tmp" "${BIN_DIR}/filternet-desktop"
            chmod +x "${BIN_DIR}/filternet-desktop"
            DESKTOP_OK=1
        else
            rm -f "${BIN_DIR}/filternet-desktop.tmp"
            printf "  Note: Could not download Desktop Studio binary; CLI installed cleanly.\n"
        fi
    fi
fi

printf "\n  Installed successfully: %s/filternet\n" "${BIN_DIR}"
if [ "${DESKTOP_OK}" -eq 1 ]; then
    printf "  Desktop Studio GUI:     %s/filternet-desktop\n" "${BIN_DIR}"
fi
case ":${PATH}:" in
    *":${BIN_DIR}:"*) ;;
    *) printf "  Add to PATH: export PATH=\"%s:\$PATH\"\n" "${BIN_DIR}" ;;
esac
printf "  Launch Desktop GUI:     filternet-desktop (or: filternet gui)\n"
printf "  Launch interactive CLI: filternet\n\n"
