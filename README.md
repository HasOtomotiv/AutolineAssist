# Autoline Assist

**Autoline Assist (Windows x86)**  - [İndir](https://github.com/HasOtomotiv/AutolineAssist/releases/download/v1.0/AutolineAssist.zip)

---
![screenshot](images/screen.gif "Autoline Asisst Screen")
---

##### Görüş ve önerileriniz için
[acikkaynak@has.com.tr](mailto:acikkaynak@has.com.tr)

## Programın gereksinimleri:
* Autoline ODBC client
* Autoline ODBC user/password
* Config dosyası: autolineassist.toml

## Programın derlenmesi:
```bash
# frontend
cd webui
npm install
npm run build
cd ..
go mod download
statik -src=webui/dist

# run
env CGO_ENABLED=0 GOOS=windows GOARCH=386 go run ./cmd

# build
env CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -ldflags="-w -s" -o ./bin/AutolineAssist.exe ./cmd

```

## Fatura karşılaştırma:
İrsaliye numarasıyla Autoline'dan alınan parçaları, ETTN ile entegratörden (eLogo / eFinans) indirilen e-fatura satırlarıyla karşılaştırır.

* Derlemek için `edoc-bridge` projesi bu klasörün yanında olmalıdır (`../edoc-bridge`).
* `edoc.toml.example` dosyasını `edoc.toml` adıyla `autolineassist.toml` dosyasının yanına kopyalayıp entegratör hesabını yazın. Bu dosya şifre içerir, git'e eklenmez.
