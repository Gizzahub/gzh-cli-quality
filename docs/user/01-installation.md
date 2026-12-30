# 설치 가이드

gzh-cli-quality를 시스템에 설치하는 모든 방법을 안내합니다.

## 목차

- [시스템 요구사항](#%EC%8B%9C%EC%8A%A4%ED%85%9C-%EC%9A%94%EA%B5%AC%EC%82%AC%ED%95%AD)
- [gz-quality 설치](#gz-quality-%EC%84%A4%EC%B9%98)
- [품질 도구 설치](#%ED%92%88%EC%A7%88-%EB%8F%84%EA%B5%AC-%EC%84%A4%EC%B9%98)
- [설치 확인](#%EC%84%A4%EC%B9%98-%ED%99%95%EC%9D%B8)
- [문제 해결](#%EB%AC%B8%EC%A0%9C-%ED%95%B4%EA%B2%B0)

______________________________________________________________________

## 시스템 요구사항

### 필수 요구사항

| 항목    | 버전                                                                         | 확인 방법       |
| ------- | ---------------------------------------------------------------------------- | --------------- |
| **Go**  | 대상 리비전의 [go.mod](../../go.mod)에서 `go`와 선택 사항인 `toolchain` 확인 | `go version`    |
| **Git** | 2.0 이상                                                                     | `git --version` |

### 선택 요구사항 (언어별)

프로젝트에서 사용하는 언어에 따라 해당 도구가 필요합니다:

| 언어                      | 도구                              | 설치 방법                                                  |
| ------------------------- | --------------------------------- | ---------------------------------------------------------- |
| **Go**                    | gofumpt, goimports, golangci-lint | [Go 도구 설치](#go-%EB%8F%84%EA%B5%AC)                     |
| **Python**                | black, ruff, pylint               | [Python 도구 설치](#python-%EB%8F%84%EA%B5%AC)             |
| **JavaScript/TypeScript** | prettier, eslint, tsc             | [Node 도구 설치](#javascripttypescript-%EB%8F%84%EA%B5%AC) |
| **Rust**                  | rustfmt, clippy                   | [Rust 도구 설치](#rust-%EB%8F%84%EA%B5%AC)                 |

______________________________________________________________________

## gz-quality 설치

### 방법 1: Go Install

[Go Install](../../README.md#go-install)에서 설치할 태그를 선택합니다.
현재 패키지 `cmd/quality`를 설치하면 실행 파일 이름은 `quality`입니다.
아래 예시의 `gz-quality` 자리에 `quality`를 사용하세요.
`gz-quality`라는 이름으로 설치하려면 다음 절의 `make install`을 사용합니다.

`go install`은 `go env GOBIN`에 표시된 디렉터리에 실행 파일을 설치합니다.
값이 비어 있으면 `go env GOPATH`의 첫 번째 경로 아래 `bin`을 확인하세요.
해당 디렉터리를 PATH에 추가한 뒤 [CLI 버전 확인](#cli-%EB%B2%84%EC%A0%84-%ED%99%95%EC%9D%B8)을 따릅니다.

______________________________________________________________________

### 방법 2: 소스에서 빌드

개발 버전이나 커스텀 빌드가 필요한 경우:

```bash
# 1. 리포지토리 클론
git clone https://github.com/Gizzahub/gzh-cli-quality.git
cd gzh-cli-quality

# 2. 빌드
make build

# 3. 실행 확인
./build/gz-quality --help

# 4. (선택) 시스템에 설치
make install  # $GOPATH/bin에 설치
```

대상 OS와 아키텍처별 바이너리는 `make build-all`로 생성합니다.
지원 대상과 출력 경로는 [빌드 규칙](../../.make/build.mk)을 참고하세요.

______________________________________________________________________

### 방법 3: 바이너리 다운로드

GitHub Releases에서 미리 빌드된 바이너리를 다운로드할 수 있습니다.

**Linux (x86_64)**:

```bash
# 다운로드
curl -LO https://github.com/Gizzahub/gzh-cli-quality/releases/latest/download/gz-quality-linux-amd64

# 실행 권한 부여
chmod +x gz-quality-linux-amd64

# 설치
sudo mv gz-quality-linux-amd64 /usr/local/bin/gz-quality

# 실행 확인
gz-quality --help
```

**macOS (Intel)**:

```bash
# 다운로드
curl -LO https://github.com/Gizzahub/gzh-cli-quality/releases/latest/download/gz-quality-darwin-amd64

# 실행 권한 부여
chmod +x gz-quality-darwin-amd64

# 설치
sudo mv gz-quality-darwin-amd64 /usr/local/bin/gz-quality

# 실행 확인
gz-quality --help
```

**macOS (Apple Silicon)**:

```bash
# 다운로드
curl -LO https://github.com/Gizzahub/gzh-cli-quality/releases/latest/download/gz-quality-darwin-arm64

# 실행 권한 부여
chmod +x gz-quality-darwin-arm64

# 설치
sudo mv gz-quality-darwin-arm64 /usr/local/bin/gz-quality

# 실행 확인
gz-quality --help
```

**Windows (PowerShell)**:

```powershell
# 다운로드
Invoke-WebRequest -Uri "https://github.com/Gizzahub/gzh-cli-quality/releases/latest/download/gz-quality-windows-amd64.exe" -OutFile "gz-quality.exe"

# PATH에 추가 (관리자 권한 필요)
Move-Item gz-quality.exe C:\Windows\System32\

# 실행 확인
gz-quality --help
```

______________________________________________________________________

### 방법 4: Docker

Docker 컨테이너로 실행:

```bash
# 이미지 빌드
docker build -t gz-quality:latest https://github.com/Gizzahub/gzh-cli-quality.git

# 실행
docker run --rm -v $(pwd):/workspace gz-quality:latest run

# Alias 설정
alias gz-quality='docker run --rm -v $(pwd):/workspace gz-quality:latest'
```

**Docker Compose**:

```yaml
# docker-compose.yml
version: '3.8'
services:
  quality:
    build: https://github.com/Gizzahub/gzh-cli-quality.git
    volumes:
      - .:/workspace
    working_dir: /workspace
```

```bash
# 실행
docker-compose run --rm quality run
```

______________________________________________________________________

## 품질 도구 설치

gz-quality가 설치되면 필요한 품질 도구를 설치합니다.

### 자동 설치 (권장)

```bash
# 프로젝트 분석 및 권장 도구 확인
gz-quality analyze

# 권장 도구 자동 설치
gz-quality install

# 특정 언어 도구만 설치
gz-quality install --language Go
gz-quality install --language Python

# 모든 지원 도구 설치
gz-quality install --all
```

______________________________________________________________________

### Go 도구

#### gofumpt (필수)

```bash
# 설치
go install mvdan.cc/gofumpt@latest

# 확인
gofumpt -version
```

#### goimports (필수)

```bash
# 설치
go install golang.org/x/tools/cmd/goimports@latest

# 확인
goimports -h
```

#### golangci-lint (필수)

```bash
# macOS/Linux
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# 또는 Go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Windows (PowerShell, 관리자 권한)
Invoke-WebRequest -Uri https://github.com/golangci/golangci-lint/releases/latest/download/golangci-lint-windows-amd64.exe -OutFile golangci-lint.exe
Move-Item golangci-lint.exe $env:GOPATH\bin\

# 확인
golangci-lint --version
```

______________________________________________________________________

### Python 도구

#### black (필수)

```bash
# pip 사용
pip install black

# pipx 사용 (권장)
pipx install black

# uv 사용 (최신)
uv tool install black

# 확인
black --version
```

#### ruff (필수)

```bash
# pip 사용
pip install ruff

# pipx 사용 (권장)
pipx install ruff

# uv 사용 (최신)
uv tool install ruff

# 확인
ruff --version
```

#### pylint (선택)

```bash
# pip 사용
pip install pylint

# pipx 사용
pipx install pylint

# 확인
pylint --version
```

**Python 도구 PATH 설정**:

```bash
# pip로 설치한 경우
export PATH="$HOME/.local/bin:$PATH"

# pipx로 설치한 경우 (자동으로 PATH 추가됨)
pipx ensurepath
```

______________________________________________________________________

### JavaScript/TypeScript 도구

#### Node.js 설치 확인

```bash
# Node.js 버전 확인
node --version

# npm 버전 확인
npm --version
```

**Node.js 설치 (필요시)**:

```bash
# macOS (Homebrew)
brew install node

# Ubuntu/Debian
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs

# Windows (Chocolatey)
choco install nodejs
```

#### prettier (필수)

```bash
# 전역 설치
npm install -g prettier

# 또는 프로젝트별 설치
npm install --save-dev prettier

# 확인
prettier --version
```

#### eslint (필수)

```bash
# 전역 설치
npm install -g eslint

# 또는 프로젝트별 설치
npm install --save-dev eslint

# 확인
eslint --version
```

#### TypeScript (TypeScript 프로젝트 전용)

```bash
# 전역 설치
npm install -g typescript

# 또는 프로젝트별 설치
npm install --save-dev typescript

# 확인
tsc --version
```

______________________________________________________________________

### Rust 도구

#### Rust 설치 확인

```bash
# Rust 버전 확인
rustc --version
cargo --version
```

**Rust 설치 (필요시)**:

```bash
# Linux/macOS
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh

# Windows
# https://rustup.rs/ 에서 rustup-init.exe 다운로드 후 실행
```

#### rustfmt (필수)

```bash
# 설치
rustup component add rustfmt

# 확인
rustfmt --version
cargo fmt --version
```

#### clippy (필수)

```bash
# 설치
rustup component add clippy

# 확인
cargo clippy --version
```

______________________________________________________________________

## 설치 확인

### CLI 버전 확인

Bash 또는 Zsh에서 설치한 실행 파일 이름에 맞는 명령 하나를 실행합니다.

```bash
# Go Install로 설치한 quality
go version -m "$(command -v quality)"

# gz-quality라는 이름으로 설치한 경우
go version -m "$(command -v gz-quality)"
```

`mod` 행에서 모듈 경로가 `github.com/Gizzahub/gzh-cli-quality`인지 확인합니다.
`go install`로 릴리스 태그를 지정했다면 그 옆의 모듈 버전이 지정한 태그와 일치해야 합니다.
빌드 정보가 없거나 버전이 `(devel)`이면 이 출력만으로는 릴리스 태그를 확인할 수 없습니다.

### 품질 도구 버전 확인

`gz-quality version`은 설치된 린터와 포매터 등 관리 대상 도구의 버전을 표시합니다.

______________________________________________________________________

## 문제 해결

### "gz-quality: command not found"

Go Install로 설치했다면 [실행 파일 이름](#gz-quality-%EC%84%A4%EC%B9%98)이 `quality`인지 먼저 확인합니다.
실행 파일 디렉터리가 PATH에 없다면 다음과 같이 추가합니다.

**해결**:

```bash
# Bash 또는 Zsh에서 Go Install 경로를 현재 세션에 추가
bin_dir=$(go env GOBIN)
if [ -z "$bin_dir" ]; then
  go_path=$(go env GOPATH)
  bin_dir="${go_path%%:*}/bin"
fi
export PATH="$bin_dir:$PATH"
```

______________________________________________________________________

### "go: command not found"

**원인**: Go 미설치

**해결**:

**macOS**:

```bash
brew install go
```

**Linux (Ubuntu/Debian)**:

```bash
sudo apt update
sudo apt install golang-go
```

**Windows**:

1. https://go.dev/dl/ 에서 설치 프로그램 다운로드
1. 설치 후 시스템 재시작

______________________________________________________________________

### 도구가 감지되지 않음

**원인**: 도구 미설치 또는 PATH 문제

**해결**:

```bash
# 1. 도구 설치 확인
which gofumpt
which black
which prettier

# 2. 없으면 설치
gz-quality install

# 3. PATH 확인
echo $PATH

# 4. 수동 설치 (예: gofumpt)
go install mvdan.cc/gofumpt@latest
```

______________________________________________________________________

### 권한 오류 (Permission denied)

**원인**: 설치 디렉토리 쓰기 권한 없음

**해결**:

**Linux/macOS**:

```bash
# 사용자 디렉토리에 설치 (sudo 불필요)
# Go 도구는 $GOPATH/bin에 자동 설치됨

# Python 도구는 --user 플래그 사용
pip install --user black ruff

# npm은 prefix 설정
npm config set prefix ~/.npm-global
export PATH=~/.npm-global/bin:$PATH
```

**Windows**:

- PowerShell을 관리자 권한으로 실행
- 또는 사용자 디렉토리에 설치

______________________________________________________________________

### macOS "개발자를 확인할 수 없음" 오류

**원인**: macOS Gatekeeper 보안

**해결**:

```bash
# 1. 바이너리 실행 권한 부여
xattr -d com.apple.quarantine /usr/local/bin/gz-quality

# 2. 또는 시스템 환경설정에서 "보안 및 개인 정보 보호" → "일반" → "확인 없이 열기"
```

______________________________________________________________________

### Docker 관련 문제

**문제**: "Cannot connect to Docker daemon"

**해결**:

```bash
# Docker 실행 확인
docker ps

# Docker 시작
# macOS/Windows: Docker Desktop 실행
# Linux:
sudo systemctl start docker

# 현재 사용자를 docker 그룹에 추가
sudo usermod -aG docker $USER
```

______________________________________________________________________

## 업그레이드

### gz-quality 업그레이드

[설치 방법](#gz-quality-%EC%84%A4%EC%B9%98)에 따라 원하는 릴리스 태그로 다시 설치하고
[CLI 버전](#cli-%EB%B2%84%EC%A0%84-%ED%99%95%EC%9D%B8)을 확인합니다. 소스 빌드는 대상 리비전에서 `make install`을 실행합니다.

### 품질 도구 업그레이드

```bash
# 모든 도구 업그레이드
gz-quality upgrade

# 특정 도구만 업그레이드
gz-quality upgrade golangci-lint
gz-quality upgrade ruff

# 수동 업그레이드
go install mvdan.cc/gofumpt@latest           # Go 도구
pip install --upgrade black ruff             # Python 도구
npm update -g prettier eslint typescript     # Node 도구
rustup update                                # Rust 도구
```

______________________________________________________________________

## 제거

### gz-quality 제거

```bash
# Go install로 설치한 경우
rm $(go env GOPATH)/bin/gz-quality

# 소스에서 빌드한 경우
rm /usr/local/bin/gz-quality

# Docker 이미지 제거
docker rmi gz-quality:latest
```

### 품질 도구 제거

```bash
# Go 도구
rm $(go env GOPATH)/bin/gofumpt
rm $(go env GOPATH)/bin/goimports
rm $(go env GOPATH)/bin/golangci-lint

# Python 도구
pip uninstall black ruff pylint
# 또는
pipx uninstall black ruff pylint

# Node 도구
npm uninstall -g prettier eslint typescript

# Rust 도구
rustup component remove rustfmt clippy
```

______________________________________________________________________

## 다음 단계

설치가 완료되었습니다! 이제 다음 단계로 진행하세요:

1. **[빠른 시작 가이드](./00-quick-start.md)** - 첫 실행 및 기본 사용법
1. **[설정 가이드](./03-configuration.md)** - 프로젝트 맞춤 설정
1. **[사용 예제](./02-examples.md)** - 실전 워크플로우 패턴
1. **[CI/CD 통합](../integration/CI_INTEGRATION.md)** - 자동화 설정

______________________________________________________________________

**문제가 계속되면**: [문제 해결 가이드](./05-troubleshooting.md) 또는 [GitHub Issues](https://github.com/Gizzahub/gzh-cli-quality/issues) 참조
