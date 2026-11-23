# 复核取件

源代码和报告均经工蜂wego-ai/dingwei Git独立读取。下列外部复核报告commit不是本发布源的祖先；只fetch本清账分支的新克隆需额外fetch对应review refs，再运行check_coords，不能把本机已有对象冒称新克隆自带。

- `review/coder56solzzc/c5-archive-review-20261120`：a0e7591f43ab027b498a4c1ef1eba084f5b30d85。
- `review/coder56solzzc/dedup-a-review-20261120`：d0e91d88427a7ebe2787b8dc989dbe33d5234a28。
- `review/coder56solzzc/r62-n6-design-20261119`：132e723fc53a0a0b2d5037d07552614fe6c142f1。
- `review/qwen38mvb4/live-targets-review-20261120`：26a6b9c6a947cf2695d0cea7789f1d9565c5652b。
- `review/opus50tc2k/rulings`：95d2a40adc1b8cc053b0e0582da8a143b5651420，补154。
- `ops/prodops-r63-g2-ro-20261123`：68d8a53ce74a523153325975426d082cdb785a3d。

作者C5/DEDUP/helper/LT/N6报告与r63集成765a18bc均为发布源祖先可取。旧TABLE的45项历史坐标同样须保留对象；check_coords实核全部377引用。精确SHA与path以MANIFEST和TABLE为准；分支如前进，不以新tip替换冻结SHA。
