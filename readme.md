# apprendre à mettre en place un swagger et une api user

il faut d'abord installer gin
```
go install github.com/swaggo/swag/cmd/swag@latest
go get -u github.com/gin-gonic/gin
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files
```

## lancer le swagger
```
swag init
```

## lancer le serveur go 
```
go run main.go
```


## Ajout de vault 
installé le sdk de vault
```
go get github.com/hashicorp/vault/api
```

installé vault sur mac
```
brew install vault
vault --version
```
lancer le serveur
```
vault server -dev
```
il a va générer un root token qu'il faudra copier dans un autre terminal
```
==> Vault server started! Log data will stream to this terminal.
...
Root Token: s.VOTRE_NOUVEAU_TOKEN_RACINE_ICI
...
```
executer la commande dans un autre terminal
```
# 1. Définir l'adresse (souvent déjà fait, mais assurez-vous)
export VAULT_ADDR='http://127.0.0.1:8200'

# 2. Login avec le nouveau token !
vault login s.VOTRE_NOUVEAU_TOKEN_RACINE_ICI
```
Une fois connecté, on peut écrire notre secret:
```
vault kv put secret/jwt-signing-key token_key="mon_vrai_secret_jwt"
```

utiliser un générateur de chaine
```
openssl rand -base64 32
```
enfin relancer l'api
```
go run main.go
```
