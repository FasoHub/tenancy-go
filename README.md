# FasoHub Tenancy for Laravel Go (`tenancy-go`)

> Architecture multi-tenant (isolation par base, schéma ou colonne) pour Laravel Go — port idiomatique de `stancl/tenancy`.

[![Priorité](https://img.shields.io/badge/priorit%C3%A9-P1-blue)](https://github.com/FasoHub/ecosystem)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-green.svg)](LICENSE)

## À propos

`tenancy-go` fait partie de l’écosystème [FasoHub](https://github.com/FasoHub/ecosystem). Il porte les fonctionnalités de `stancl/tenancy` vers **Laravel Go**.

- Dépôt Rust frère : [`FasoHub/tenancy-rs`](https://github.com/FasoHub/tenancy-rs)
- Roadmap globale : [`FasoHub/ecosystem`](https://github.com/FasoHub/ecosystem)
- Suivi de parité : [`docs/parity.md`](docs/parity.md)

## Installation

```bash
go get github.com/fasohub/tenancy-go
```

## Compatibilité

| `tenancy-go` | Laravel Go | Référence Laravel PHP |
|---|---|---|
| `0.1.x` (en préparation) | `0.4.x` | `11.x`, `12.x` (`stancl/tenancy`) |

## Développement local

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Contribuer & Sécurité

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) et [SECURITY.md](SECURITY.md).

## Licence

Distribué sous licence [MIT](LICENSE).
