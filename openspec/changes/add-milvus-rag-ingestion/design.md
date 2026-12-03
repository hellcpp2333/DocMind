# Design

## Existing conventions to preserve

- `config/config.go` 娴ｈ法鏁?TOML tag閵嗕礁绁甸崗銉ョ础闁板秶鐤嗙紒鎾寸€崪?`Config.Validate()`閵?- `router` 閸欘亝鏁為崘宀冪熅閻㈡唻绱滼WT 閸?`router/router.go` 閻ㄥ嫬鍨庣紒鍕厬缂佺喍绔撮幐鍌濇祰閵?- `controller` 鐠愮喕鐭?Gin 閸欏倹鏆熺紒鎴濈暰閸?`controller.Response` 閸濆秴绨查敍娑楃瑹閸旓繝鏁婄拠顖濇祮閹诡澀璐熼悳鐗堟箒 `code.Code...`閵?- `service` 鐠愮喕鐭楁稉姘缂傛牗甯撻敍灞藉彆閸忓崬顦婚柈銊︽箛閸斺€愁吂閹撮顏弨鎯ф躬 `common` 娑撳鈧?- 婢舵牠鍎?HTTP 鐞涘奔璐熷ù瀣槸娴ｈ法鏁?`httptest.Server`閿涘本鏌囩懛鈧惇鐔风杽鐠囬攱鐪伴弬瑙勭《閵嗕浇鐭惧鍕┾偓浣筋嚞濮瑰倷缍嬮崪灞芥惙鎼存棃鏁婄拠顖樷偓?- 閺冦儱绻旀担璺ㄦ暏閺嶅洤鍣惔?`log`/`log.Printf`閿涘奔绗夊妤勭翻閸?Token閵嗕竸PI Key閵嗕竸uthorization 閹存牕鐣弫缈犵瑐娴肩姴鍞寸€瑰箍鈧?
## Target flow

```text
POST /api/v1/file/upload
  -> JWT userName
  -> multipart 鐎瑰鍙忛弽锟犵崣
  -> SHA-256 閸愬懎顔愰幐鍥╂睏
  -> OSS 娣囨繂鐡ㄩ崢鐔奉潗閺傚洣娆?  -> MinerU 鐟欙絾鐎介獮鎯板箯閸?Markdown/缂佹挻鐎崠鏍波閺?  -> common/chunker 閸掑洨澧?  -> Embedding
  -> Milvus 閹靛綊鍣洪崘娆忓弳
  -> 鏉╂柨娲栭弬鍥ㄣ€傜紒鎾寸亯

RAG chat
  -> JWT userName
  -> optional document_ids ownership validation
  -> Embedding query
  -> Milvus search: user_id + optional document_id filter
  -> Bailian Rerank candidate chunks
  -> TopN chunks
  -> existing RAG prompt and model generation
```

## Proposed modules and file placement

閸欘亝鏌婃晶鐐扮瑢閺冦垺婀侀崚鍡楃湴鐎电懓绨查惃鍕侀崸妤嬬礉娑撳秴鍨卞铏瑰缁?`dto` 閻╊喖缍嶉敍?
```text
common/documentparser/
    mineru.go
    mineru_test.go
common/chunker/
    chunker.go
    chunker_test.go
common/milvus/
    client.go
    schema.go
    client_test.go
common/rerank/
    bailian.go
    bailian_test.go
model/
    rag_document.go
    rag_document_dto.go
    rag_document_test.go
dao/ragdocument/
    repository.go
controller/file/
    file.go
router/file.go
service/file/file.go
common/rag/rag.go
config/config.go
config/config.example.toml
```

DTO 閺€鎯ф躬閻滅増婀?`model` 閻╊喖缍嶉敍宀勪紥瀵邦亜缍嬮崜宥夈€嶉惄顔炬畱 `model/message.go`閵嗕梗model/session.go` 瑜版帞琚弬鐟扮础閵嗗倽瀚㈢€圭偟骞囬崣鎴犲箛瀹稿弶婀侀崥灞芥倳閺傚洣娆㈤幋鏍侀崸妤嬬礉鎼存梹澧跨仦鏇炵暊閿涘奔绗夐柌宥咁槻閸掓稑缂撻妴?
## Configuration

閸?`config/config.go` 婢х偛濮為悪顒傜彌闁板秶鐤嗙紒鎾寸€敍灞借嫙瀹撳苯鍙?`Config`閿?
```go
type MinerUConfig struct {
    APIURL                string `toml:"apiUrl"`
    APIToken              string `toml:"apiToken"`
    RequestTimeoutSeconds int    `toml:"requestTimeoutSeconds"`
    TaskTimeoutSeconds    int    `toml:"taskTimeoutSeconds"`
    PollIntervalSeconds   int    `toml:"pollIntervalSeconds"`
}

type MilvusConfig struct {
    Address       string `toml:"address"`
    Username      string `toml:"username"`
    Password      string `toml:"password"`
    Token         string `toml:"token"`
    Database      string `toml:"database"`
    Collection    string `toml:"collection"`
    Dimension     int    `toml:"dimension"`
    MetricType    string `toml:"metricType"`
    CandidateTopK int    `toml:"candidateTopK"`
    TopN          int    `toml:"topN"`
}

type RAGRerankConfig struct {
    Enabled         bool   `toml:"enabled"`
    BaseURL         string `toml:"baseUrl"`
    APIKey          string `toml:"apiKey"`
    Model           string `toml:"model"`
    CandidateTopK   int    `toml:"candidateTopK"`
    TopN            int    `toml:"topN"`
    TimeoutSeconds  int    `toml:"timeoutSeconds"`
    MaxRetries      int    `toml:"maxRetries"`
    FailurePolicy   string `toml:"failurePolicy"`
}
```

鐎涙顔岄崥宥呯安娴犮儵銆嶉惄顔肩杽闂勫懘鈧鐣鹃惃?MinerU API 閸滃瞼娅ㄩ悙?Rerank 鐠囬攱鐪伴崡蹇氼唴娑撳搫鍣敍姹縪ken 閸?Key 閸欘亜婀崘鍛摠娑擃厺濞囬悽顭掔礉缁€杞扮伐闁板秶鐤嗛崣顏囧厴閺€鎯у窗娴ｅ秶顑侀妴淇橵alidate()` 鐟曚焦鐗庢?URL閵嗕浇顓荤拠浣蜂繆閹垬鈧浇绉撮弮韬测偓浣烘樊鎼达负鈧箑opK閵嗕箑opN閵嗕府etricType 閸滃苯銇戠拹銉х摜閻ｃ儻绱濇稉宥堫唶瑜版洘鏅遍幇鐔风摟濞堢偣鈧?
## Milvus data model

娴ｈ法鏁ゆ稉鈧稉顏勫彙娴?Collection閿涘苯缂撶拋顔肩摟濞堢绱?
```text
id             VarChar primary key
user_id        VarChar
 document_id   VarChar
chunk_id       Int64
content        VarChar
source         VarChar
file_name      VarChar
page_number    Int64 nullable
heading_path   VarChar
content_hash   VarChar
vector         FloatVector
created_at     Int64
```

`id` 韫囧懘銆忛悽杈ㄦ箛閸旓紕顏悽鐔稿灇閿涘奔绗夐懗鎴掍繆娴犺顓归幋椋庮伂閿涙稒甯归懡鎰暠 `user_id`閵嗕梗document_id`閵嗕梗chunk_id` 閸滃苯鍞寸€硅瀵氱痪鍦矋閹存劗菙鐎?ID閵嗗倸鍟撻崗銉ゅ▏閻劍澹掗柌?Insert/Upsert閿涘苯鍨归梽銈嗗瘻 `user_id` 閸?`document_id` 閺夆€叉閹笛嗩攽閵嗕景ollection閵嗕礁鎮滈柌蹇曞偍瀵洖鎷伴崝鐘烘祰閻樿埖鈧胶鏁?`common/milvus` 缁狅紕鎮婇妴?
## Document ingestion

`common/documentparser` 閸欘亣绀嬬拹?MinerU HTTP 鐠嬪啰鏁ら妴浣锋崲閸斅ょ枂鐠囶潿鈧胶绮ㄩ弸婊€绗呮潪钘夋嫲閸濆秴绨查弽锟犵崣閿涘矁绻戦崶鐐恒€嶉惄顔煎敶闁劎娈戠紒鎾寸€崠鏍ㄦ瀮濡楋綇绱辨稉宥囨纯閹恒儱鍟?OSS閵嗕府ilvus 閹存牗鏆熼幑顔肩氨閵?
`common/chunker` 閹恒儲鏁圭紒鎾寸€崠鏍ㄦ瀮濡楋綇绱濇导妯哄帥閹稿鐖ｆ０妯糕偓浣诡唽閽€濮愨偓渚€銆夐棃銏犳嫲鐞涖劍鐗告潏鍦櫕閸掑洤鍨庨敍宀冪Т鏉╁洭鏆辨惔锕€鎮楅幐澶婂綖鐎?鐎涙顑侀崚鍥у瀻閿涘矁绶崙鍝勫瘶閸?`document_id`閵嗕梗chunk_id`閵嗕梗page_number` 閸?`heading_path` 閻?`schema.Document` 閹存牠銆嶉惄顔侥侀崹瀣ㄢ偓?
`service/file` 鐠愮喕鐭楅敍?
1. 閺嶏繝鐛欓悽銊﹀煕闊偂鍞ら崪?multipart 閺傚洣娆㈤崚妤勩€冮敍?2. 闂勬劕鍩楅弬鍥︽閺佷即鍣洪妴浣稿礋閺傚洣娆㈡径褍鐨崪灞锯偓璇层亣鐏忓骏绱?3. 閺嶏繝鐛欓幍鈺佺潔閸氬秲鈧府IME閵嗕焦鏋冩禒璺恒仈閸滃瞼鈹栭弬鍥︽閿?4. 鐠侊紕鐣?SHA-256 楠炶埖瀚嗙紒婵嗘倱娑撯偓閻劍鍩涢惃鍕櫢婢跺秴鍞寸€圭櫢绱?5. 娣囨繂鐡?OSS 閸樼喐鏋冮敍?6. 鐠嬪啰鏁?MinerU閵嗕礁鍨忛悧鍥モ偓涓抦bedding 閸?Milvus閿?7. 閸︺劋鎹㈡稉鈧銉ャ亼鐠愩儲妞傛潻鏂挎礀閺勫海鈥橀柨娆掝嚖楠炴儼顔囪ぐ鏇熸瀮濡楋絿濮搁幀渚婄礉娑撳秴鍟撻崗銉р敄閸掑洨澧栭妴?
## Retrieval and rerank

`common/rag` 娣囨繄鏆€瑜版挸澧犵€甸€涚瑐鐏炲倻娈?RAG 鐠囶厺绠熼敍灞肩稻鎼存洖鐪伴弴鎸庡床 Redis Indexer/Retriever閿?
```go
func NewRAGIndexer(indexID, embeddingModel string) (*RAGIndexer, error)
func (r *RAGIndexer) IndexContent(ctx context.Context, content, source string) error
func NewRAGQuery(ctx context.Context, username string, documentIDs []string) (*RAGQuery, error)
func (r *RAGQuery) RetrieveDocuments(ctx context.Context, query string) ([]*schema.Document, error)
```

娑撳搫鍣虹亸鎴炴￥閸忚櫕鏁奸崝顭掔礉閻滅増婀佺拫鍐暏閸欘垯浜掗崗鍫モ偓姘崇箖缁?`documentIDs` 娣囨繃瀵旈崗銊╁劥閺傚洦銆傚Λ鈧槐顫幢閼卞﹤銇夐幒褍鍩楅崳銊ユ嫲閺堝秴濮熺仦鍌氼杻閸旂姴褰查柅澶婄摟濞堥潧鎮楅敍灞藉晙鐏忓棗鍙炬导鐘烩偓鎺戝煂 RAG 閺屻儴顕楅懠鍐ㄦ纯閵嗗倹澧嶉張?Milvus 閺屻儴顕楅柈钘夌箑妞よ瀵橀崥顐㈢秼閸撳秶鏁ら幋閿嬫蒋娴犺绱漙documentIDs` 閸欘亣鍏樻担婊€璐熸０婵嗩樆鏉╁洦鎶ら弶鈥叉閵?
Milvus 閸忓牆褰崶?`candidateTopK`閿涘瞼娅ㄩ悙?Rerank 閹恒儲鏁归梻顕€顣介崪灞解偓娆撯偓澶婂瀼閻楀浄绱濇潻鏂挎礀缂佸繗绻冮崫宥呯安閺嶏繝鐛欓惃鍕瀻閺佹澘鎷伴幒鎺戠碍缂佹挻鐏夐敍灞炬付缂佸牅绻氶悾?`TopN`閵嗕縼erank 婢惰精瑙﹂幐澶屽弾闁板秶鐤嗛幍褑顢戦敍?
- `useVectorResults`閿涙俺顔囪ぐ鏇㈡缁狙冨斧閸ョ姴鑻熸潻鏂挎礀閸氭垿鍣洪崣顒€娲栫紒鎾寸亯閿?- `returnError`閿涙俺绻戦崶?RAG 闁挎瑨顕ら妴?
姒涙顓绘担璺ㄦ暏 `useVectorResults`閿涘奔绲捐箛鍛淬€忛張澶嬫绾喗妫╄箛妤€鎷伴崣顖濐潎濞村鐡у▓鐐光偓?
## Upload and chat API

娑撳﹣绱剁捄顖滄暠娣囨繃瀵旈敍?
```text
POST /api/v1/file/upload
Authorization: JWT
Content-Type: multipart/form-data
```

鐠囬攱鐪扮紒褏鐢绘担璺ㄦ暏鐎涙顔岄崥?`file`閿涘苯鍘戠拋鎼佸櫢婢跺秴鍤悳鏉款樋娑擃亝鏋冩禒韬测偓鍌氭惙鎼存柧绻氶悾?`document_url` 閸忕厧顔愮€涙顔岄敍灞借嫙婢х偛濮為敍?
```json
{
  "status_code": 2000,
  "status_msg": "success",
  "document_url": "...",
  "documents": [
    {
      "document_id": "...",
      "file_name": "manual.pdf",
      "document_url": "...",
      "status": "indexed"
    }
  ]
}
```

閼卞﹤銇夌拠閿嬬湴閻?`document_ids` 娑撳搫褰查柅澶嬫殶缂佸嫸绱濋崝鐘插弳瑜版挸澧犲鍙夋箒閻ㄥ嫬鍨卞杞扮窗鐠囨縿鈧礁褰傞柅浣圭Х閹垰鎷板ù浣哥础閸欐垿鈧浇顕Ч鍌滅波閺嬪嫸绱辨稉宥嗘暭閸?JWT 闁村瓨娼堥崪宀€骞囬張澶婃惙鎼存柨瀵樼憗鍛偓?
## Docker deployment

閺傛澘顤冮弽鍦窗瑜?`docker-compose.milvus.yml`閿涘奔绮庨悽銊ょ艾閺堫剙婀?闁劎璁查悳顖氼暔閸氼垰濮?Milvus 閸欏﹤鍙炬笟婵婄閺堝秴濮熼妴鍌氱安閻劑鈧俺绻?`[milvus]` 闁板秶鐤嗘潻鐐村复閸︽澘娼冮崪宀冾吇鐠囦椒淇婇幁顖ょ幢Milvus 缁旑垰褰涙稉宥囨纯閹恒儲姣氶棁鎻掑煂閸忣剛缍夐敍宀€鏁撴禍褏骞嗘晶鍐偓姘崇箖閸愬懘鍎寸純鎴犵捕鐠佸潡妫堕妴鍌氬徔娴ｆ捇鏆呴崓?tag 閸︺劌鐤勯悳鐗堟閸ュ搫鐣炬稉铏圭病鏉╁洭鐛欑拠浣烘畱缁嬪啿鐣鹃悧鍫熸拱閿涘奔绗夐崷銊ゅ敩閻椒鑵戦崑鍥啎 Server 鐏忓繒澧楅張顑锯偓?
## Error and security rules

- 閹碘偓閺?MinerU閵嗕府ilvus閵嗕胶娅ㄩ悙?HTTP/RPC 鐠嬪啰鏁ら柈鍊燁啎缂?context 鐡掑懏妞傞獮鑸电墡妤犲瞼濮搁幀浣虹垳閵嗕礁鎼锋惔鏂剧秼閸滃苯绻€闂団偓鐎涙顔岄妴?- 娑撳秵濡告径鏍劥闁挎瑨顕ら崫宥呯安娑擃厾娈?Token閵嗕竸uthorization閵嗕竸PI Key 閹存牔绗傛导鐘插敶鐎圭懓鍟撻崗銉︽）韫囨ぜ鈧?- `document_ids` 韫囧懘銆忛崗鍫ョ崣鐠囦礁鐫樻禍搴＄秼閸?JWT 閻劍鍩涢敍娑楃瑝鐎涙ê婀幋鏍Ш閺?ID 娑撳秴绶辩悮顐︽饯姒涙ê鎷烽悾銉ｂ偓?- 閺傚洣娆㈤崥宥呭涧娴ｆ粈璐熼崗鍐╂殶閹诡噯绱濇稉宥堝厴閸欏倷绗岄崨鎴掓姢閹笛嗩攽閵嗕浇鐭惧鍕閹恒儲鍨?Milvus 鐞涖劏鎻蹇斿閹恒儻绱辨潻鍥ㄦ姢鐞涖劏鎻蹇庡▏閻劌寮弫鏉垮/鐎瑰鍙忔潪顑跨疅閺嬪嫰鈧姰鈧?- 鐟欙絾鐎芥径杈Е閵嗕笒mbedding 婢惰精瑙﹂妴涓甶lvus 閸愭瑥鍙嗘径杈Е閸?Rerank 闂勫秶楠囬崚鍡楀焼鐠佹澘缍嶉幙宥勭稊闂冭埖顔岄妴?- 濞村鐦担璺ㄦ暏 `httptest.Server` 妤犲矁鐦?MinerU 閸滃瞼娅ㄩ悙鑲╂畱閻喎鐤勭拠閿嬬湴閿涙背ilvus 閻╃鍙уù瀣槸鐟曞棛娲婄€涙顔岄弰鐘茬殸閵嗕浇绻冨銈堛€冩潏鎯х础閵嗕焦澹掗柌蹇撳晸閸忋儱鎷伴柨娆掝嚖閸濆秴绨查敍灞筋樆闁?Milvus 闂嗗棙鍨氬ù瀣槸闁俺绻冮弰鎯х础閻滎垰顣ㄩ崣姗€鍣洪崥顖滄暏閵