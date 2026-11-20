全量 runner round1（attempt2 C8）：aggregate_rc=2，唯一红＝新套件 G2。
定因（夹具缺陷，非渲染器）：archived-replay 模式首连发整份 unknown ring（seq1-4）后断，
渲染器重连 after=4，Hub from-seq 回放窗只含 seq>4 ⇒ 同 seq2 的归档改写不在窗内、永不达。
真实 Hub 语义下改写只作用于回放窗内事件；G3（整份回放）绿证渲染器投影正确。
修法：首连只发 seq1（input A）即断，重连 after=1 ⇒ seq2 归档改写在窗内。
修后新套件单跑三遍绿＋M1 反向刀达标（archive-suite-single-*.log／archive-suite-mutate-M1.log）。
round2 为修后全量重跑，以 round2 为权威读数；round1 其余套件全绿照常列账。
