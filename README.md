# Welcome to nd-estates-website!

```
rm -rf ./politepages-piko
cp -R ../politepages-piko ./politepages-piko
docker build -t europe-west4-docker.pkg.dev/polpix-prod/polpix/nd-estates-piko:v65 .
rm -rf ./politepages-piko
```