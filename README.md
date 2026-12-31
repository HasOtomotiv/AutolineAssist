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
Gerekenler: Go, Node.js ve GNU make.

```bash
make            # arayüz + statik + bin/AutolineAssist.exe
make backend    # yalnız exe
make frontend   # yalnız arayüz (webui2/dist)
make help       # tüm komutlar
```

Geliştirirken `make run` (sunucu) ve `make dev` (arayüz) ayrı pencerelerde çalıştırılır.

`statik/` klasörü git'te yoktur. Yeni klonlanan projede önce `make` çalıştırılmalıdır.

## Fatura <> İrsaliye karşılaştırma:
İrsaliye numarasıyla Autoline'dan alınan parçaları, ETTN ile entegratörden (eLogo / eFinans) indirilen e-fatura satırlarıyla karşılaştırır.

* Derlemek için `edoc-bridge` projesi bu klasörün yanında olmalıdır (`../edoc-bridge`).
* `edoc.toml.example` dosyasını `edoc.toml` adıyla `autolineassist.toml` dosyasının yanına kopyalayıp entegratör hesabını yazın. Bu dosya şifre içerir, git'e eklenmez.
