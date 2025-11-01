# ultilities_devops_cli


1. execute

- obs:
  -  in development use "go run main.go ......"
  -  in prodution  use "./YOUR_NAME_APP ........"


2. view cli flags
```sh
# ex: go run main.go base64 --h
go run main.go YOUR_COMMAND --h
```

## base64 command

1. execute encoder with flags
```sh
# ex: go run main.go base64 --e myword
go run main.go YOUR_COMMAND --e YOUR_WORD
# return: bXl3b3Jk
```

2. execute decoder with flags
```sh
# ex: go run main.go base64 --d bXl3b3Jk
go run main.go YOUR_COMMAND --d YOUR_BASE64
# return: myword
```

## Check Ports
Similar to nmap
```sh
# ex: go run main.go checkport --h www.google.com --p 80,443,22,56,21
go run main.go checkport --h HOST --p PORT_1, PORT_2
```

## Epoch - timer unix

- create epoch ex:
```sh
go run main.go epoch --n "31-10-2025 08:00:00"
```
- converte epoch to human ex:
```sh
go run main.go epoch --c 1761897600
```
## Base64 password generate

- run
```sh
go run main.go password
```
- with tag ex:
```sh
go run main.go  password --s 10
```

## Printscreen of site

necessary there chrome instaled in your machine

- Print screen your

```sh
go run main.go printscreen
```

-  Print screen of site

```sh
# ex: go run main.go printscreen --site www.google.com
go run main.go printscreen --site YOUR_SITE
```

## Whois

- run

```sh
go run main.go whois --host www.YOUR_DOMAIN.com.br
```
