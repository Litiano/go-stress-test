## Instruções

#### 1 - Build da imagem
```shell
docker build -t stress-test .
```

#### 2 - Executar teste
```shell
docker run --rm stress-test --url=https://google.com --requests=1000 --concurrency=10
```
