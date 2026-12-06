# TP Gin — Les bons comptes (Groupe 1)

Atelier IF, M2 MIAGE, Université de Lille — 7 décembre 2026.

Le sujet complet est dans [TP_Gin_Groupe1.pdf](TP_Gin_Groupe1.pdf).

## Avant la séance

Installez Docker Desktop et un éditeur (VS Code par exemple). Ni Go ni PostgreSQL ne sont à installer.

## Base commune

Pendant le TP, tout le monde partage la même base PostgreSQL : chaque PC lance son propre serveur Gin, mais les dépenses sont enregistrées au même endroit. Vous verrez donc les dépenses des autres participants.

L'adresse de la base est déjà dans le fichier `.env.example`. Il suffit de le copier en `.env` :

```powershell
copy .env.example .env
```

Sous macOS ou Linux : `cp .env.example .env`. Cette base ne sert que pendant l'atelier.

## Démarrer

Lancez Docker Desktop, ouvrez un terminal dans ce dossier, puis :

```powershell
docker compose -f compose.partage.yaml up -d
docker compose -f compose.partage.yaml logs --tail=80 app
curl.exe -i http://127.0.0.1:8081/readyz
curl.exe -i http://127.0.0.1:8081/api/expenses
```

Sous macOS ou Linux, écrivez `curl` à la place de `curl.exe`.

Au début, `/readyz` répond 200 et `GET /api/expenses` répond 501 : c'est normal, à vous d'écrire la route.

## Travail demandé

Complétez les deux `TODO` de `main.go` (GET puis POST `/api/expenses`). Après chaque modification :

```powershell
docker compose -f compose.partage.yaml restart app
docker compose -f compose.partage.yaml logs --tail=40 app
```

Dans le champ `author`, mettez votre prénom : cela permet de reconnaître vos dépenses dans la base commune.

Vérification sous Windows à la fin :

```powershell
powershell -ExecutionPolicy Bypass -File .\verifier_tp.ps1 -Phase fin
```

## Arrêter

```powershell
docker compose -f compose.partage.yaml down
```

## Si la base commune ne répond pas

Vous pouvez travailler avec une base locale sur votre PC, en remplaçant `compose.partage.yaml` par `compose.local.yaml` dans les commandes ci-dessus. Dans ce cas, vous ne voyez pas les dépenses des autres.

Ce mini-service n'a pas d'authentification : ne l'exposez pas sur Internet.
