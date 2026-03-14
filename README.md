# Platform Engineering Golden Path — Workshop

> Build a complete Internal Developer Platform from scratch
> on your local MacBook, one command at a time.

---

## What you will build

By the end of this workshop a developer can open a Backstage portal,
fill out a form, click Create, and have a running app on Kubernetes
in minutes — with no kubectl, no Helm commands, no tickets.

---

## Repository structure

```
platform-eng/                     this repo — workshop root
├── README.md                     start here
├── platform-infra/               cluster, IaC, GitOps manifests
├── golden-app/                   Go airline app, Helm chart, CI
└── platform-backstage/           Backstage IDP portal
```

---

## Phase overview

| Phase | What you build | Where to find instructions |
|-------|---------------|---------------------------|
| **0** | Tools · repos · Kind cluster · Traefik · Flux | This README (Steps 1–10), then `platform-infra/cluster/README.md` |
| **1** | OpenTofu — namespace, RBAC, secrets, PVC | `platform-infra/tofu/README.md` |
| **2** | Go airline app · Dockerfile · Helm chart | `golden-app/README.md` |
| **3** | Flux HelmRelease — deploy via GitOps | `platform-infra/flux/README.md` |
| **4** | GitHub Actions CI pipeline | `golden-app/README.md` |
| **5** | Backstage IDP portal | `platform-backstage/README.md` |

---

## Prerequisites

- MacBook with Apple Silicon (M1/M2/M3/M4)
- Docker Desktop installed and running
- Homebrew installed
- Git installed
- VSCode installed
- GitHub account (free tier is fine)

---

## Step 1 — verify Docker Desktop is running

```bash
docker info
```

Look for `Server Version:` in the output.
If you see `Cannot connect to the Docker daemon` — open Docker Desktop
and wait for it to finish starting, then retry.

---

## Step 2 — install tools

Install each tool individually. Each command is followed by a
verify step so you know it worked before moving on.

**kind** — creates a local Kubernetes cluster inside Docker:
```bash
brew install kind
kind version
```

**kubectl** — the Kubernetes command-line tool:
```bash
brew install kubectl
kubectl version --client
```

**helm** — Kubernetes package manager:
```bash
brew install helm
helm version
```

**tofuenv** — OpenTofu version manager (OpenTofu is the open-source
Terraform fork with identical HCL syntax):
```bash
brew install tofuenv
tofuenv install 1.8.4
tofuenv use 1.8.4
tofu version
```

The `tofu version` output must say `OpenTofu` not `Terraform`.

**flux** — GitOps CD engine:
```bash
brew install fluxcd/tap/flux
flux version --client
```

**gh** — GitHub CLI:
```bash
brew install gh
gh version
```

**go** — Go programming language:
```bash
brew install go
go version
```

**nvm and Node.js 20** — required for Backstage:
```bash
brew install nvm
```

Add nvm to your shell by opening `~/.zshrc` and adding these
two lines at the bottom:
```
export NVM_DIR="$HOME/.nvm"
[ -s "$(brew --prefix)/opt/nvm/nvm.sh" ] && \. "$(brew --prefix)/opt/nvm/nvm.sh"
```

Load the changes:
```bash
source ~/.zshrc
```

Install Node 20:
```bash
nvm install 20
nvm use 20
nvm alias default 20
node --version
```

---

## Step 3 — open a fresh terminal tab

Open a new terminal tab now. Some tools update your PATH during
installation and the new tab picks up those changes.

In the new tab, run every verify command again to confirm:
```bash
kind version
kubectl version --client
helm version
tofu version
flux version --client
gh version
go version
node --version
```

All should return version strings with no errors.

---

## Step 4 — authenticate with GitHub CLI

```bash
gh auth login
```

When prompted:
- Where do you use GitHub? → `GitHub.com`
- What is your preferred protocol? → `HTTPS`
- Authenticate Git with your GitHub credentials? → `Yes`
- How would you like to authenticate? → `Login with a web browser`

Verify it worked:
```bash
gh auth status
```

---

## Step 5 — create the platform-eng repo on GitHub

Make sure you are inside the `platform-eng` folder:
```bash
pwd
```

Create the repo on GitHub:
```bash
gh repo create platform-eng \
  --public \
  --description "Platform Engineering Golden Path workshop"
```

Initialise Git, add files, and push:
```bash
git init
git add .
git commit -m "phase 0: workshop root — readmes and gitignores"
git branch -M main
git remote add origin https://github.com/$(gh api user --jq '.login')/platform-eng.git
git push -u origin main
```

Verify it is on GitHub:
```bash
gh repo view platform-eng --web
```

---

## Step 6 — create platform-infra

```bash
gh repo create platform-infra \
  --public \
  --description "Kind cluster config, OpenTofu IaC, Flux GitOps manifests"
```

Clone it into your workspace:
```bash
git clone https://github.com/$(gh api user --jq '.login')/platform-infra.git
```

---

## Step 7 — create golden-app

```bash
gh repo create golden-app \
  --public \
  --description "Go airline API, PostgreSQL, Helm chart, GitHub Actions CI"
```

```bash
git clone https://github.com/$(gh api user --jq '.login')/golden-app.git
```

---

## Step 8 — create platform-backstage

```bash
gh repo create platform-backstage \
  --public \
  --description "Backstage IDP: Scaffolder templates, catalog, TechDocs"
```

```bash
git clone https://github.com/$(gh api user --jq '.login')/platform-backstage.git
```

Verify all three folders exist:
```bash
ls -la
```

You should see `platform-infra/`, `golden-app/`, and `platform-backstage/`.

---

## Step 9 — copy Phase 0 files into each repo

The archive you downloaded contains starter files for each repo.
Copy them in:

```bash
cp platform-infra/cluster/README.md  ./platform-infra/cluster/
cp platform-infra/cluster/kind-config.yaml ./platform-infra/cluster/
cp platform-infra/README.md ./platform-infra/
cp golden-app/README.md     ./golden-app/
cp platform-backstage/README.md ./platform-backstage/
```

> Adjust the source paths to wherever you extracted the archive.

---

## Step 10 — open VSCode and commit each repo

Open the workspace:
```bash
code .
```

Read through the files, then commit each repo:

```bash
cd platform-infra
git add .
git commit -m "phase 0: kind cluster config + traefik + flux bootstrap"
git push origin main
cd ..
```

```bash
cd golden-app
git add .
git commit -m "phase 0: initial readme and gitignore"
git push origin main
cd ..
```

```bash
cd platform-backstage
git add .
git commit -m "phase 0: initial readme and gitignore"
git push origin main
cd ..
```

---

## What is next

Repos are created and files are committed.
Now build the cluster:

**Continue to: `platform-infra/cluster/README.md`**
