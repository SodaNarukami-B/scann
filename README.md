# Scann - simply scanner
**scann** will help you with first steps in pentest like search hosts and scanning ports.
> Caution: scann is a study project. Not for commecial use

### Feautures 
- Network scanning: shows reachble hosts in local network
- Port scanning: shows open and closed ports. Also shows banners from service on port
- Simply iface: easy to run on any os

### How to use:
For use i recomend build repo to binary file first:
``` shell
# For linux
GOOS=linux GOARCH=amd64 go build .

# For windows 
GOOS=windows GOARCH=amd64 go build .
```

Then just lauch binary:
``` shell
# On linux
./scann ...

# On windows
./scann.exe ...
```

**Thank for your visit!**

