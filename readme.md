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
