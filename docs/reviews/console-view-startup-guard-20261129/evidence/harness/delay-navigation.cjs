// 调查专用网络故障：原回归脚本与产品字节不变，仅延迟 iframe 文档响应。
const http=require('http');const create=http.createServer;
http.createServer=function(...args){const i=args.findIndex(x=>typeof x==='function');if(i>=0){const handler=args[i];args[i]=function(req,res){if(/^\/view\/[^/?]+(?:\?|$)/.test(req.url))return setTimeout(()=>handler(req,res),1200);return handler(req,res)}}return create.apply(this,args)};
