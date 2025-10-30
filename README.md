# ultilities_devops_cli

# cobra cli
1.
```
go mod init YOUR_NAMA_APP
```
2. install
```
go install github.com/spf13/cobra-cli@latest
```
```
# go get -u github.com/spf13/cobra/cobra@v1.3.0
go get -u github.com/spf13/cobra/cobra@vlatest
```

3. generate structure
```
cobra-cli init .
```
4. add your comand ex: base64
```
cobra-cli add base64
```

5. execute
obs: in development use "go run main.go ......"
     in prodution befor the build use "./YOUR_NAME_APP ........"

execute command simple
```
go run main.go YOUR_COMMAND
```

6. view cli flags
```
# ex: go run main.go base64 -h
go run main.go YOUR_COMMAND -h
```

## base64 command

1. execute encoder with flags
```
# ex: go run main.go base64 -e myword
go run main.go YOUR_COMMAND -e YOUR_WORD
# return: bXl3b3Jk
```

2. execute decoder with flags
```
# ex: go run main.go base64 -d bXl3b3Jk
go run main.go YOUR_COMMAND -d YOUR_BASE64
# return: myword
```
