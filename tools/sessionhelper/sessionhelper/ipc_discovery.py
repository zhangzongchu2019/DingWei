"""Private endpoint hints, bound to the helper in this caller's ancestry.

No roster, network lookup, credentials, or fallback to another seat's socket.
The module is also installed beside standalone send.py; stdlib only.
"""
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import tempfile


class EndpointUnavailable(OSError):
    pass


def process_identity(pid):
    try:
        fields=(Path('/proc')/str(pid)/'stat').read_text().rsplit(')',1)[1].split()
        return int(fields[1]),fields[19]
    except (OSError,ValueError,IndexError):
        try:
            result=subprocess.run(['/bin/ps','-o','ppid=','-o','lstart=','-p',str(pid)],capture_output=True,text=True,timeout=1,check=True)
            parent,started=result.stdout.strip().split(None,1)
            return int(parent),started
        except (OSError,ValueError,subprocess.SubprocessError):
            raise EndpointUnavailable('helper process identity unavailable') from None


def private_directory(path):
    info=path.lstat()
    if not stat.S_ISDIR(info.st_mode) or info.st_uid!=os.getuid() or info.st_mode&0o022:
        raise EndpointUnavailable('unsafe endpoint directory')


def identity(seat,key_id,socket_path):
    """Non-secret config binding inherited before CLI adapters snapshot env."""
    return {'seat':seat,'key_id':key_id,'socket':str(Path(socket_path).absolute())}


def record_path(home,seat,socket_path):
    name=hashlib.sha256((seat+'\0'+str(Path(socket_path).absolute())).encode()).hexdigest()[:24]+'.json'
    return Path(home)/'.dingwei'/'ipc-endpoints'/name


def publish(home,seat,socket_path,key_id):
    if not seat or not key_id:
        raise EndpointUnavailable('missing helper seat identity')
    base=Path(home)/'.dingwei'
    base.mkdir(parents=True,exist_ok=True,mode=0o700);private_directory(base)
    directory=base/'ipc-endpoints'
    directory.mkdir(exist_ok=True,mode=0o700);private_directory(directory)
    name=record_path(home,seat,socket_path).name
    _,started=process_identity(os.getpid())
    info=os.lstat(socket_path)
    if not stat.S_ISSOCK(info.st_mode) or info.st_uid!=os.getuid():
        raise EndpointUnavailable('helper socket is not bound')
    value=dict(identity(seat,key_id,socket_path),version=2,helper_pid=os.getpid(),helper_start=started,
               socket_dev=info.st_dev,socket_ino=info.st_ino)
    fd,tmp=tempfile.mkstemp(prefix='.endpoint-',dir=directory)
    try:
        with os.fdopen(fd,'w') as f:json.dump(value,f);f.flush();os.fsync(f.fileno())
        os.replace(tmp,directory/name)
    finally:
        if os.path.exists(tmp):os.unlink(tmp)
    return str(directory/name)


def resolve(env):
    explicit=env.get('SH_MCP_IPC_SOCK') or env.get('DINGWEI_MCP_IPC_SOCK')
    if explicit:return explicit
    home=Path(env.get('HOME') or Path.home()).absolute()
    directory=home/'.dingwei'/'ipc-endpoints'
    try:
        expected=json.loads(env.get('DINGWEI_MCP_IPC_IDENTITY',''))
        if not isinstance(expected,dict) or set(expected)!={'seat','key_id','socket'}:
            raise EndpointUnavailable('missing seat binding')
        if not all(isinstance(expected[k],str) for k in expected) or not expected['seat'] or not expected['key_id'] or not os.path.isabs(expected['socket']):
            raise EndpointUnavailable('invalid seat binding')
        private_directory(directory.parent);private_directory(directory)
        hinted=env.get('DINGWEI_MCP_IPC_DISCOVERY')
        if hinted:
            candidate=Path(hinted)
            if candidate.parent!=directory:raise EndpointUnavailable('endpoint scope mismatch')
            paths=[candidate]
        else:
            paths=list(directory.glob('*.json'))
            if len(paths)>64:raise EndpointUnavailable('too many endpoint records')
        ancestors={};pid=os.getpid()
        for _ in range(64):
            if pid<=1 or pid in ancestors:break
            parent,started=process_identity(pid);ancestors[pid]=started;pid=parent
        matches=[]
        for path in paths:
            try:
                fd=os.open(path,os.O_RDONLY|getattr(os,'O_NOFOLLOW',0))
                with os.fdopen(fd) as f:
                    info=os.fstat(f.fileno())
                    if not stat.S_ISREG(info.st_mode) or info.st_uid!=os.getuid() or info.st_mode&0o077 or info.st_size>8192:continue
                    item=json.load(f)
                if item.get('version')!=2 or type(item.get('helper_pid')) is not int:continue
                if any(item.get(k)!=v for k,v in expected.items()):continue
                if ancestors.get(item['helper_pid'])!=item.get('helper_start'):continue
                address=item.get('socket')
                if not isinstance(address,str) or not os.path.isabs(address):continue
                info=os.lstat(address)
                if not stat.S_ISSOCK(info.st_mode) or info.st_uid!=os.getuid():continue
                if type(item.get('socket_dev')) is not int or type(item.get('socket_ino')) is not int:continue
                if (info.st_dev,info.st_ino)!=(item['socket_dev'],item['socket_ino']):continue
                matches.append(address)
            except (OSError,ValueError,TypeError,AttributeError):continue
        if len(matches)==1:return matches[0]
    except (OSError,ValueError):pass
    raise EndpointUnavailable('cannot identify this seat IPC socket; set SH_MCP_IPC_SOCK or DINGWEI_MCP_IPC_SOCK')
