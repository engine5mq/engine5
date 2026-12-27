# AES kuralları

[English](../en/rules.md) · [AES](./README.md)

Kurallar `aes.rules.json` dosyasında üç ayrı listede tutulur:

| Liste | Ne zaman kullanılır |
|---|---|
| [`rules`](#event-kuralları-rules) | Teslim edilmiş ama işlenememiş event'leri tekrar göndermek ve temizlemek için |
| [`target_rules`](#hedef-grup-kuralları-target_rules) | Bir grubun event'i mutlaka alması gerekiyorsa, grup kapalı olsa bile |
| [`request_rules`](#requestresponse-loglarının-saklanması) | Seçilen request/response loglarını saklamak için |

Kurallar başlangıçta okunur. Değişiklikten sonra AES'i yeniden başlatın.

## Event kuralları (`rules`)

Boş bir `rules` listesi event loglamasını sürdürür, bu listeye bağlı retry ve
temizlemeyi kapatır.

```json
{
  "rules": [
    {
      "event_subject_key": "order.created",
      "instance_group": "^orders$",
      "instance_name": "*",
      "try_after": 30,
      "try_count": 5,
      "consumption_timeout": 120,
      "on_consumption_timeout": "try",
      "remove_successful_timeout": 3600,
      "remove_failed_timeout": 86400
    },
    {
      "event_subject_key": { "regex": "^payment\\." }
    }
  ]
}
```

| Alan | Varsayılan | Anlamı |
|---|---|---|
| `event_subject_key` | Zorunlu | String: birebir subject; `{"regex":"..."}`: Go regex |
| `instance_group` | `"*"` | Kuralın uygulanacağı tüketici grubu; `"*"` veya regex |
| `instance_name` | `"*"` | Kuralın uygulanacağı ilk tüketicinin ismi; `"*"` veya regex |
| `try_after` | `0` | Hata/timeout sonrası bekleme, saniye; `0`: retry yok |
| `try_count` | `0` | İlk gönderim hariç retry sayısı; `0`: sınırsız |
| `consumption_timeout` | `0` | Teslimat sonrası sonuç bekleme, saniye; `0`: süre sınırı yok |
| `on_consumption_timeout` | `"keep"` | Süre dolunca `keep`, `try` veya `remove` |
| `remove_successful_timeout` | `3600` | Başarıdan sonra saklama, saniye; `0`: otomatik silinmez |
| `remove_failed_timeout` | `0` | Terminal başarısızlıktan sonra saklama, saniye; `0`: otomatik silinmez |

Birden fazla eşleşmede ilk kural kazanır. Regex için tüm değeri eşleştirmek
istiyorsanız `^...$` kullanın. `"*"` özel bir tümünü eşleştirme değeridir, regex
olarak derlenmez. Negatif süre/sayı, geçersiz regex ve bilinmeyen alanlar
başlangıçta hata verir. Kurallar başlangıçta okunur; hot reload yoktur.

Event kuralıyla eşleşmeyen event teslimatları yalnızca loglanır, otomatik temizlenmez.
Her takip edilen teslimatta kural değerleri saklanır; kuralları değiştirmek veya
AES'i yeniden başlatmak bekleyen teslimatın sayacını/deadline'ını sıfırlamaz.

### Consumption timeout

- `keep`: Kayıt korunur; otomatik retry/temizleme yapılmaz. Sonradan gelen
  consumption sonucu yine uygulanır.
- `try`: Timeout tüketim hatası sayılır. `try_after` ve `try_count` uygulanır.
  Retry kapalıysa/limit tükenmişse başarısız saklama süresi uygulanır.
- `remove`: Süre dolunca kayıt ve ilişkili logları silinir; retry yapılmaz.
  Bu açık bir veri kaybı tercihidir, varsayılan değildir.

`consumption_timeout=0` olduğunda action ne olursa olsun timeout çalışmaz.
Son retry gönderilmesi tek başına başarısızlık değildir; sonuç veya
yapılandırılmış timeout beklenir. Başarıda limit dolmasa bile retry durur ve
başarılı saklama süresi başlar. Bekleyen/sınırsız retry kayıtları başarısız
saklama süresi doldu diye silinmez.

## Hedef grup kuralları (`target_rules`)

`rules` yalnızca event bir tüketiciye **teslim edildikten** sonra takip başlatır.
Tüketici grubu kapalıysa (ör. ödeme anında Lotus çökmüşse) `EVENT_DELIVERED`
gelmez ve kaçırılan teslimat fark edilmez. Event'i başka bir grup dinliyorsa
broker `EVENT_NO_LISTENER` da göndermez. `target_rules`, event'i **mutlaka
alması gereken** grupları tanımlar:

```json
{
  "rules": [],
  "target_rules": [
    {
      "event_subject_key": { "regex": "^postral/payment" },
      "target_groups": ["tetakent-postral-lotus"],
      "target_instance": "lotus-1",
      "delivery_grace": 5,
      "max_pending": 86400,
      "try_after": 60,
      "try_count": 20,
      "consumption_timeout": 120,
      "on_consumption_timeout": "try"
    }
  ]
}
```

| Alan | Varsayılan | Anlamı |
|---|---|---|
| `event_subject_key` | Zorunlu | `rules` ile aynı: birebir subject veya `{"regex":"..."}` |
| `target_groups` | Zorunlu | Event'i alması gereken grupların **birebir** adları (regex değil); her grup ayrı takip edilir |
| `target_instance` | Boş | Retry'larda tercih edilen instance; bağlı değilse gruptaki herhangi bir dinleyici kullanılır. Tek hedef grup gerektirir |
| `delivery_grace` | `5` | Broker event'i aldıktan sonra gruba teslimatın beklenme süresi, saniye; en az `1` |
| `max_pending` | `0` | İlk alınıştan itibaren yeni retry başlatılabilecek süre, saniye; dolunca kayıt `exhausted` olur. `0`: sınırsız |

`try_after`, `try_count`, `consumption_timeout`, `on_consumption_timeout`,
`remove_successful_timeout` ve `remove_failed_timeout` alanları `rules` ile
aynı anlam ve varsayılanlara sahiptir. Grup/instance regex filtreleri yoktur.

Akış:

1. `EVENT_RECEIVED`: ilk eşleşen hedef kuralı, her hedef grup için
   `awaiting_delivery` durumunda bir kayıt açar; body bu logdan alınır.
2. Gruba `EVENT_DELIVERED` gelirse kayıt `awaiting_result` olur ve normal
   tüketim akışı (timeout, `CONSUMING_ERROR`, retry) uygulanır.
3. `delivery_grace` dolarsa veya `EVENT_NO_LISTENER` gelirse teslimat hatası
   sayılır ve `try_after` sonra `RETRY_EVENT` hedef gruba gönderilir.
4. Grup hâlâ kapalıysa broker `RETRY_NO_TARGET` döner; bu `try_count`
   tüketmez. Kapalı kalma süresini `max_pending` ile sınırlayın.

Hedef kuralı kendi gruplarının sahibidir: bu gruplar için `rules` listesine
bakılmaz; diğer gruplar `rules` ile takip edilmeye devam eder. `EVENT_RECEIVED`
logu kaçırılsa bile gruba gelen `EVENT_DELIVERED` hedef kuralıyla takip edilir.
`target_instance` yalnızca retry'ları etkiler; ilk dağıtımı broker yapar.
Sabit bir instance hedeflemek için client'ın tekil bir `instanceId` ile
bağlanması gerekir; ad kullanımdaysa broker yeni bağlantıya
başka bir ad verir ve `target_instance` onu bulamaz.

Tap kaybı veya `delivery_grace` süresinden uzun broker gecikmesi, teslim edilmiş
bir event'in tekrar gönderilmesine yol açabilir. Tüketicide `originalMessageId`
bazlı idempotency zorunlu kabul edilmelidir.

## Request/response loglarının saklanması

Event kurallarından bağımsız, isteğe bağlı bir `request_rules` listesi kullanılır:

```json
{
  "rules": [],
  "request_rules": [
    {
      "request_subject_key": { "regex": "^postral/important/" },
      "remove_timeout": 30
    },
    {
      "request_subject_key": "audit/payment-details",
      "remove_timeout": 0
    }
  ]
}
```

| Alan | Varsayılan | Anlamı |
|---|---|---|
| `request_subject_key` | Zorunlu | Birebir subject string'i veya `{"regex":"..."}` |
| `remove_timeout` | `3600` | İlk gözlenen request logundan itibaren saklama süresi, saniye; `0`: süresiz sakla |

İlk eşleşen request kuralı kazanır. Grup/instance filtresi veya retry alanı
yoktur; request'ler tekrar gönderilmez. Saklama kararı tüm request/response
akışına aynı `messageId` üzerinden uygulanır:
`REQUEST_RECEIVED`, `REQUEST_ROUTED`, `REQUEST_NO_TARGET`,
`RESPONSE_RECEIVED`, `RESPONSE_DELIVERED`.

**Varsayılan kaydetmemektir.** Eşleşmeyen request'lerin body'leri DB'ye hiç
yazılmaz. `request_rules` listesini eklememek veya boş bırakmak bu davranışı
etkinleştirir; event kuralları request'lere uygulanmaz.

Eşleşen request'in subject'i, saklama süresi ve deadline'ı `aes_request`
tablosunda tutulur. Subject'i boş gelen response, bu kayıttan tamamlanır.
Yeni bir response, tek başına saklama kaydı başlatmaz; request'i gözlenmemiş
veya temizlenmiş response'lar kaydedilmez.

Pozitif süre **cevaptan değil ilk request logunun AES tarafından alınmasından**
başlar; sonraki loglar süreyi uzatmaz. Cevap/hata gelmese bile süresi dolan
request'in tüm ilişkili request/response logları ve metadata'sı temizlenir.
Süre dolduğu anda gelen response kaydedilmez; geç gelen response silinmiş
request'i yeniden açmaz. `remove_timeout=0` kayıtları süresiz tutar; varsayılan
"kaydetme" ile aynı anlamda değildir.

Kurallar başlangıçta okunur. AES'i yeniden başlatın; önceden seçilmiş request'ler
kendi kayıtlı süreleriyle devam eder. Önceki sürümden kalan, saklama metadata'sı
olmayan request/response logları **otomatik veya geriye dönük silinmez**.

## JSON Schema ve örnek manifest

- [Aktif manifest](../../../aes.rules.json): kaynak koddan çalıştırırken varsayılan olarak okunan dosya.
  Docker imajı bunun yerine `/config/aes.rules.json` dosyasını okur.
- [Örnek manifest](../../../aes.rules.example.json): üç event, bir hedef grup ve iki request politikası gösterir; kaynak koddan çalıştırırken
  otomatik olarak etkinleştirilmez.
- [JSON Schema](../../../aes.rules.schema.json): alan tiplerini, zorunlu alanları,
  enum seçeneklerini, varsayılanları ve sayısal sınırları tanımlar.

VS Code için [workspace ayarları](../../../.vscode/settings.json) aktif ve örnek
manifesti yerel şemaya bağlar. Alan açıklamaları, otomatik tamamlama ve JSON
doğrulama çalışır; şema dosyasını indirmek için ağ bağlantısı gerekmez.
`default` değerleri bilgilendiricidir; eksik alanların varsayılanlarını AES uygular.

**Manifest içine `$schema` eklemeyin.** AES bilinmeyen kök alanları reddeder.
Şema ilişkisi editör ayarlarında tutulur. Başka bir dosya adı kullanıyorsanız
`json.schemas` içindeki `fileMatch` listesine onu ekleyin. Şema Go regex sözdizimini
doğrulamaz; regex derlemesi başlangıçta AES tarafından yapılır.

Tüm süreler tam sayı saniyedir, `0..9223372036` aralığındadır.
`try_count` negatif olmayan bir `int64` değeridir. Alan adları büyük/küçük harfe
duyarlıdır; örneğin `ON_CONSUMTATION_TIMEOUT` yerine
`on_consumption_timeout` kullanın.

## Örnek manifestin davranışı

1. `order.created`: yalnızca `orders` grubunun `orders-worker-` ile başlayan
   instance'larına yapılan ilk teslimatları takip eder. Hata sonrası 30 saniye
   bekler, en fazla 5 retry yapar. 120 saniyede sonuç gelmezse hata sayar.
   Başarıları 1 saat, terminal hataları 1 gün saklar.
2. `^payment\.`: `payment.` ile başlayan subject'ler, tüm gruplar ve instance'lar
   için geçerlidir. Açık hatalarda 60 saniye arayla sınırsız retry yapar.
   300 saniyede sonuç gelmezse `keep` nedeniyle kaydı korur ve otomatik işlem
   yapmaz. Başarılı kayıtlar 1 saat sonra silinir.
3. `temporary.notification`: retry yapmaz. 600 saniyede sonuç gelmezse kayıt ve
   ilişkili logları siler; başarılı kayıtları 60 saniye saklar. Diğer alanlarda
   varsayılanlar uygulanır.
4. Hedef `^payment\.completed$`: `billing` grubunun bu event'i almasını
   bekler. 5 saniyede teslim edilmezse 60 saniye arayla, tercihen `billing-1`
   instance'ına, en fazla 20 retry yapar. 1 gün boyunca teslim edilemezse
   denemeyi bırakır; terminal hataları 7 gün saklar.
5. Request `audit/payment-details`: request/response loglarını 1 gün saklar.
6. Request `^audit/permanent/`: eşleşen request/response loglarını süresiz saklar.
   Diğer request'ler kaydedilmez.

Denemek için örnekten ihtiyacınız olan kuralları aktif manifestin `rules`
listesine kopyalayın veya `E5_AES_RULES_FILE=aes.rules.example.json` ayarlayıp
AES'i yeniden başlatın. İkinci seçenek örnekteki **tüm** kuralları etkinleştirir;
özellikle `remove` politikasının veri silebileceğini dikkate alın.
