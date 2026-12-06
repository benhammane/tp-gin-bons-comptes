# TP Gin — Les bons comptes (Groupe 1)

Atelier IF, M2 MIAGE, Université de Lille — 7 décembre 2026.

Le sujet complet est dans [TP_Gin_Groupe1.pdf](TP_Gin_Groupe1.pdf).

## Avant la séance

Installez Docker Desktop et un éditeur (VS Code par exemple). Ni Go ni PostgreSQL ne sont à installer.

## Démarrer

Lancez Docker Desktop, ouvrez un terminal dans ce dossier, puis :

```powershell
docker compose -f compose.local.yaml up -d
docker compose -f compose.local.yaml logs --tail=80 app
curl.exe -i http://127.0.0.1:8081/readyz
curl.exe -i http://127.0.0.1:8081/api/expenses
```

Sous macOS ou Linux, écrivez `curl` à la place de `curl.exe`.

Au début, `/readyz` répond 200 et `GET /api/expenses` répond 501 : c'est normal, à vous d'écrire la route.

## Travail demandé

Complétez les deux `TODO` de `main.go` (GET puis POST `/api/expenses`). Après chaque modification :

```powershell
docker compose -f compose.local.yaml restart app
docker compose -f compose.local.yaml logs --tail=40 app
```

Vérification sous Windows à la fin :

```powershell
powershell -ExecutionPolicy Bypass -File .\verifier_tp.ps1 -Phase fin
```

## Arrêter

```powershell
docker compose -f compose.local.yaml down
```

Chaque poste a sa propre base. Ce mini-service n'a pas d'authentification : ne l'exposez pas sur Internet.
