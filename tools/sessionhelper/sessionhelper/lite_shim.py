"""External tool schemas/dispatch, reusing the stdio shim and IPC framing."""
import json
from .lite_config import SCOPES, LiteError

SCHEMAS = {
    'list_online': {'type':'object','properties':{},'additionalProperties':False},
    'send_message': {'type':'object','properties':{'to':{'type':'string'},'body':{'type':'string'},
        'client_message_id':{'type':'string'},'expect_reply':{'type':'boolean'},'wait_reply_seconds':{'type':'number'}},
        'required':['to','body','client_message_id'],'additionalProperties':False},
    'wait_for_messages': {'type':'object','properties':{'wait_seconds':{'type':'number','minimum':0,'maximum':25}},'additionalProperties':False},
    'ack': {'type':'object','properties':{'delivery_id':{'type':'string'},'generation':{'type':'integer','minimum':1},'phase':{'const':'received'}},
        'required':['delivery_id','generation','phase'],'additionalProperties':False},
    'lite_status': {'type':'object','properties':{},'additionalProperties':False},
}


def validate_arguments(name, args):
    if not isinstance(name,str) or name not in SCHEMAS or not isinstance(args,dict):
        raise LiteError('operation_not_allowed')
    schema = SCHEMAS[name]
    if set(args)-set(schema['properties']) or set(schema.get('required',()))-set(args):
        raise LiteError('invalid_arguments')
    for key,value in args.items():
        if key in ('wait_seconds','wait_reply_seconds'):
            if type(value) not in (int,float) or not 0 <= value <= 25:
                raise LiteError('invalid_arguments')
        elif key == 'generation':
            if type(value) is not int or not 1 <= value < 2**63:
                raise LiteError('invalid_arguments')
        elif key == 'expect_reply':
            if type(value) is not bool:
                raise LiteError('invalid_arguments')
        elif not isinstance(value,str) or not value:
            raise LiteError('invalid_arguments')
    if name == 'ack' and args['phase'] != 'received':
        raise LiteError('invalid_arguments')
    if name == 'send_message' and len(args['client_message_id']) > 128:
        raise LiteError('invalid_arguments')


def dispatch(req, Response, ipc_request):
    if req.method == 'initialize':
        return Response(id=req.id,result={'protocolVersion':'2024-11-05','capabilities':{'tools':{}},
                                          'serverInfo':{'name':'dingwei-lite','version':'1'}})
    if req.method == 'tools/list':
        return Response(id=req.id,result={'tools':[{'name':name,'description':'本地lite '+name,
                                                   'inputSchema':schema}for name,schema in SCHEMAS.items()]})
    if req.method != 'tools/call':
        return Response(id=req.id,error={'code':-32601,'message':'operation_not_allowed'})
    name = (req.params or {}).get('name')
    arguments = (req.params or {}).get('arguments',{})
    try:
        validate_arguments(name,arguments)
        value = ipc_request({'type':'lite_tool_v1','name':name,'arguments':arguments},
                            timeout=30 if name == 'wait_for_messages' else 10)
        return Response(id=req.id,result={'isError':bool(value.get('error')),
            'content':[{'type':'text','text':json.dumps(value,ensure_ascii=False)}]})
    except Exception:
        # No exception repr or remote body (both may contain a credential).
        code = 'operation_not_allowed' if not isinstance(name,str) or name not in SCHEMAS else 'operation_failed'
        return Response(id=req.id,result={'isError':True,'content':[{'type':'text','text':json.dumps({'error':code,'outcome':'unknown','retryable':False})}]})
