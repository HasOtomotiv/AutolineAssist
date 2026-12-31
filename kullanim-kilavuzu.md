# Autoline Asist Kullanım Kılavuzu

Autoline Asist, Autoline'daki parça ve fatura bilgilerini tarayıcıda gösterir, karşılaştırır ve dosyaya aktarır. Autoline'da hiçbir kaydı değiştirmez.

## Açılış

Tarayıcıda `http://SUNUCU:8080/AutolineAssist/` adresini açın. `SUNUCU` yerine yazılacak adı IT bölümünden öğrenin.

| Uygulama | Ne işe yarar? |
|---|---|
| e-Fatura Bilgileri | Autoline belge numarasıyla e-faturanın bilgilerini gösterir |
| Yedek Parça Transfer | Sipariş veya WIP parçalarını dosyaya aktarır |
| Fatura / İrsaliye Karşılaştırma | Teslim alınan parçaları tedarikçi faturasıyla karşılaştırır, tek belgenin listesini de verir |

Sağ üstteki güneş/ay simgesi açık ve koyu tema arasında geçer, dişli simgesi renkleri değiştirir. Üstteki "Autoline Asist" yazısı menüye döner.

## Fatura / İrsaliye Karşılaştırma

### Ne yazarsanız ne gelir?

| Doldurduğunuz alanlar | Düğme | Sonuç |
|---|---|---|
| Lokasyon + irsaliye no + ETTN | **Karşılaştır** | İki belge karşılaştırılır |
| Lokasyon + irsaliye no | **İrsaliyeyi getir** | Autoline'da teslim alınan parçalar listelenir |
| Yalnız ETTN | **Faturayı getir** | Faturadaki parçalar listelenir |

Son iki durumda karşılaştırma yapılmaz. Listeyi **CSV indir** ile Excel'e aktarabilirsiniz.

- **Autoline irsaliye no:** Autoline'daki teslim alma numarası, örneğin `485753`. Faturada yazan `YPY2026000485753` değil.
- **ETTN:** Faturanın üzerindeki 36 karakterlik numara. Fatura numarasından farklıdır.
- Düğme basılmıyorsa bir alan eksik veya ETTN hatalıdır.

### Karşılaştırma nasıl yapılır?

1. Parça numaralarındaki boşluk ve işaretler atılır, kod sadeleştirilir. Örneğin `MA247 880 59 01/65`, `A247880590165` olur.
2. Aynı koddaki satırlar iki tarafta da toplanır. `5 (2 satır)`, iki satırın toplamının 5 olduğunu gösterir.
3. Adet ve birim fiyat karşılaştırılır.

Farklar **fatura eksi irsaliye** olarak yazılır. Adet farkı −1 ise faturada, teslim alınandan bir adet az vardır.

### Tolerans

Birim fiyatta bu tutara kadar olan fark eşit sayılır. `0,5` gibi küçük veya daha büyük bir sayı yazabilirsiniz. Liste hemen yenilenir. Adet farkına tolerans uygulanmaz.

> Yüksek bir tolerans gerçek fiyat farklarını "Eşleşen" altında gizler. Son yazdığınız değer hatırlandığı için sonuca bakmadan önce kutuyu kontrol edin.

### Listeyi süzme

**Adet farkı**, **Tutar farkı** ve **Eşleşen** düğmelerinden basılı olanların parçaları görünür. Aynı anda birden fazlası basılı olabilir.

| Durum | Anlamı |
|---|---|
| Eşleşti | Adet aynı, birim fiyat farkı tolerans içinde |
| Adet farkı | Adetler farklı |
| Fiyat farkı | Birim fiyat farkı toleranstan büyük |
| Adet ve fiyat farkı | İkisi de farklı |
| Faturada yok | Parça teslim alınmış, faturada yok |
| İrsaliyede yok | Parça faturada var, bu irsaliyede yok |

Sütun başlığına tıklayınca liste o sütuna göre sıralanır.

### Tek belge listesi

- **Gruplu:** Aynı parçanın satırları toplanır, birim fiyat ortalamadır.
- **Satırlar:** Belgedeki satırlar tek tek görünür.

İrsaliye listesinde parça adı yoktur, yerine Autoline'daki parça numarası görünür.

### CSV ve yazdırma

- **CSV indir:** Dosya Türkçe Excel'de çift tıklayınca açılır. Karşılaştırma dosyasında, düğmelerle gizlediğiniz parçalar da dahil **bütün** parçalar bulunur. Tek belge dosyası, seçili olan Gruplu veya Satırlar görünümünü içerir.
- **Yazdır:** Yalnız ekranda listelenen parçalar A4 dikey basılır. Yazdırma penceresinde kenar boşluğunu **Varsayılan** bırakın.

## Yedek Parça Transfer

1. **WIP / Sipariş** seçin ve numarasını yazın.
2. **Lokasyon** ve **Dosya Formatı** (SO, CSV veya XFR) seçin.
3. **İndir**'e basın.

Dosya adı siparişte `P`, WIP'te `W` ile başlar, örneğin `P123456.csv`. Parça bulunamazsa dosya inmez, ekranda uyarı çıkar.

## e-Fatura Bilgileri

**Autoline Dok. No** yazıp **Ara**'ya basın. Müşteri adı, fatura no, tutar, tarih, posta kutusu, ETTN ve WIP no görünür. 2019'dan önceki faturalar aranmaz.

## Hatırlanan seçimler

Tema, lokasyon ve tolerans bu tarayıcıda saklanır. Lokasyon iki ekranda ortaktır: birinde değiştirirseniz diğerinde de değişir.

## Sorun giderme

| Ekrandaki mesaj | Ne yapmalı? |
|---|---|
| Bu lokasyonda bu numarayla teslim alınmış parça bulunamadı | Lokasyonu ve irsaliye numarasını kontrol edin |
| Entegratörde bu ETTN ile fatura bulunamadı | ETTN'yi faturadan yeniden kopyalayın |
| İrsaliye Autoline'dan okunamadı / Autoline'dan okunamadı | Alttaki açıklamayla birlikte IT'ye bildirin |
| ... "rejected the user or password" ... | Autoline şifresi hatalı. Tekrar denemek işe yaramaz, IT'ye bildirin |
| Fatura entegratörden alınamadı | Biraz sonra yeniden deneyin, sürerse IT'ye bildirin |
| Entegratör hesabı tanımlı değil | IT'ye bildirin |
