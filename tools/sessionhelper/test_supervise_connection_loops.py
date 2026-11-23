"""T-078 回归:WS 断开后,绑在这条连接上的循环必须**全部**被收掉。

背景(实测,非推断):
  · Hub 侧 8 个失败时刻逐条查过 —— 连接健康、conn_seq 不变、client_present=true
    照常入队,**没有任何关闭/错误码事件**。
  · helper 收件库同 8 条记为 failed,error="no close frame received or sent",
    且是在收到后 0.05~0.2 秒内盖上的、attempts=1。
  · 投递号与 Hub 日志逐个对得上。
=> 断的不是 Hub 看到的那条连接,而是本进程里一条早该死掉的旧循环。
"""
import asyncio
import contextlib
import gc
import io
import sys
import types
import unittest

# 只取被测函数,不导入整包(整包会拉起驱动/网络依赖)
import importlib.util
import os

_spec_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "sessionhelper", "app.py")


def _load_supervise():
    """从 app.py 源码里单独取出被测函数,避免 import 整个模块的副作用。"""
    src = open(_spec_path, encoding="utf-8").read()
    start = src.index("async def supervise_connection_loops")
    end = src.index("\nclass ", start)
    ns = {"asyncio": asyncio}
    exec(compile(src[start:end], _spec_path, "exec"), ns)
    return ns["supervise_connection_loops"]


supervise = _load_supervise()


class SuperviseConnectionLoops(unittest.IsolatedAsyncioTestCase):

    async def bounded(self, coro):
        try:
            return await asyncio.wait_for(coro, timeout=1.0)
        except TimeoutError:
            self.fail("connection supervisor did not finish within the synthetic test deadline")

    async def test_clean_receive_eof_cancels_siblings(self):
        """A normal WebSocket iterator EOF must close this connection generation."""
        started, stopped = asyncio.Event(), asyncio.Event()

        async def recv():
            await started.wait()

        async def sender():
            started.set()
            try:
                await asyncio.Future()
            finally:
                stopped.set()

        task = asyncio.create_task(supervise([recv(), sender()]))
        try:
            done, _ = await asyncio.wait([task], timeout=0.2)
            self.assertIn(task, done, "clean EOF left the connection supervisor waiting forever")
            await task
            self.assertTrue(stopped.is_set())
        finally:
            task.cancel()
            await asyncio.gather(task, return_exceptions=True)

    async def test_normal_sender_exit_also_closes_generation(self):
        started, stopped = asyncio.Event(), asyncio.Event()

        async def receiver():
            started.set()
            try:
                await asyncio.Future()
            finally:
                stopped.set()

        async def sender():
            await started.wait()

        task = asyncio.create_task(supervise([receiver(), sender()]))
        try:
            done, _ = await asyncio.wait([task], timeout=0.2)
            self.assertIn(task, done)
            await task
            self.assertTrue(stopped.is_set())
        finally:
            task.cancel()
            await asyncio.gather(task, return_exceptions=True)

    async def test_twenty_clean_disconnects_leave_no_old_workers(self):
        active, peak = 0, 0
        for _ in range(20):
            started = asyncio.Event()

            async def recv():
                await started.wait()

            async def worker():
                nonlocal active, peak
                active += 1
                peak = max(peak, active)
                started.set()
                try:
                    await asyncio.Future()
                finally:
                    active -= 1

            task = asyncio.create_task(supervise([recv(), worker()]))
            try:
                done, _ = await asyncio.wait([task], timeout=0.2)
                self.assertIn(task, done)
                await task
                self.assertEqual(active, 0, "a disconnected worker survived into the next generation")
            finally:
                task.cancel()
                await asyncio.gather(task, return_exceptions=True)
        self.assertEqual(peak, 1)

    async def test_return_waits_for_async_sibling_cleanup(self):
        started, cleanup_done = asyncio.Event(), asyncio.Event()

        async def recv():
            await started.wait()

        async def worker():
            started.set()
            try:
                await asyncio.Future()
            finally:
                await asyncio.sleep(0.02)
                cleanup_done.set()

        await self.bounded(supervise([recv(), worker()]))
        self.assertTrue(cleanup_done.is_set(), "supervisor returned before asynchronous cleanup finished")

    async def test_empty_worker_list_returns(self):
        await self.bounded(supervise([]))

    async def test_siblings_are_cancelled_when_one_raises(self):
        """① 核心:一个循环抛异常后,兄弟循环必须停,不得带着死 ws 继续跑。"""
        ticks = {"n": 0}

        async def recv_loop():
            await asyncio.sleep(0.02)
            raise RuntimeError("no close frame received or sent")

        async def worker():
            while True:
                ticks["n"] += 1
                await asyncio.sleep(0.005)

        with self.assertRaises(RuntimeError):
            await self.bounded(supervise([recv_loop(), worker()]))
        before = ticks["n"]
        await asyncio.sleep(0.1)          # 模拟外层重连那段时间
        self.assertEqual(ticks["n"], before,
                         f"旧 worker 在连接已断后仍在跑({before}->{ticks['n']}) —— T-078 根因复现")

    async def test_original_exception_still_propagates(self):
        """② 语义不得变:第一个异常照样向外抛,外层重连逻辑依赖它。"""
        async def boom():
            raise ValueError("原样抛出")

        async def idle():
            await asyncio.sleep(10)

        with self.assertRaises(ValueError):
            await self.bounded(supervise([boom(), idle()]))

    async def test_cancellation_propagates_to_all(self):
        """③ 外部取消 supervise 本身时,子循环同样要收掉(重启/退出路径)。"""
        started = {"a": False, "b": False}
        done = {"a": False, "b": False}

        async def loop(name):
            started[name] = True
            try:
                await asyncio.sleep(10)
            except asyncio.CancelledError:
                done[name] = True
                raise

        task = asyncio.ensure_future(supervise([loop("a"), loop("b")]))
        await asyncio.sleep(0.02)
        self.assertTrue(all(started.values()), "前置:两个循环都应已启动")
        task.cancel()
        with self.assertRaises(asyncio.CancelledError):
            await self.bounded(task)
        self.assertTrue(all(done.values()), f"未全部收到取消: {done}")

    async def test_positive_control_bare_gather_still_leaks(self):
        """④ 阳性对照:同样场景下,**裸 gather** 必须仍然泄漏。

        否则说明本测试的场景根本触发不了该缺陷,①的通过就毫无意义
        ——「不可能失败的检查等于没检查」。
        """
        ticks = {"n": 0}

        async def recv_loop():
            await asyncio.sleep(0.02)
            raise RuntimeError("no close frame received or sent")

        async def worker():
            while True:
                ticks["n"] += 1
                await asyncio.sleep(0.005)

        with self.assertRaises(RuntimeError):
            await asyncio.gather(recv_loop(), worker())
        before = ticks["n"]
        await asyncio.sleep(0.1)
        self.assertGreater(ticks["n"], before,
                           "裸 gather 竟未泄漏 —— 本测试场景无法证伪,①不可信")

    async def test_cleanup_exceptions_are_retrieved_and_sanitized(self):
        """RR3-2:取消清理阶段抛出的异常必须被取回,不得漏给事件循环。

        子任务在 cancel 清理的 finally 里抛异常时,它以该异常(而非取消)终态,
        落在 asyncio.wait 返回的 done 集里。supervisor 必须取回该异常并按既有
        消毒口径只记类型名,事件循环不得出现 Task exception was never retrieved。
        """
        ready = asyncio.Event()
        events = []
        captures = io.StringIO()
        loop = asyncio.get_running_loop()
        prior = loop.get_exception_handler()

        class SanitizedFixtureError(Exception):
            pass

        async def cleanup_failure():
            ready.set()
            try:
                await asyncio.Event().wait()
            finally:
                raise SanitizedFixtureError('offline-cleanup-marker')

        loop.set_exception_handler(
            lambda loop, ctx: events.append(ctx.get('message', '')))
        try:
            with contextlib.redirect_stdout(captures):
                task = asyncio.create_task(supervise([cleanup_failure()]))
                await ready.wait()
                task.cancel()
                await asyncio.gather(task, return_exceptions=True)
                del task
                gc.collect()
                await asyncio.sleep(0)
                gc.collect()
            self.assertEqual(events, [],
                             'SUPERVISOR_STOP_DROPS_CHILD_EXCEPTION_RETRIEVAL')
            logged = captures.getvalue()
            self.assertIn('SanitizedFixtureError', logged)
            self.assertNotIn('offline-cleanup-marker', logged)
        finally:
            loop.set_exception_handler(prior)

    async def test_late_child_failure_after_bounded_release_is_retrieved(self):
        """RR3-2:三轮放行后才完成的任务,其异常同样必须被取回。

        不合作子任务顶过全部三轮有界取消,supervisor 记明确日志后放行;子任务
        稍后以异常终态时,终态钩子必须取回并按类型名记录,不得出现漏取事件。
        """
        ready = asyncio.Event()
        stop = asyncio.Event()
        events = []
        captures = io.StringIO()
        children = {}
        loop = asyncio.get_running_loop()
        prior = loop.get_exception_handler()

        class SanitizedFixtureError(Exception):
            pass

        async def stubborn():
            children['child'] = asyncio.current_task()
            ready.set()
            while not stop.is_set():
                try:
                    await stop.wait()
                except asyncio.CancelledError:
                    pass
            raise SanitizedFixtureError('offline-late-marker')

        loop.set_exception_handler(
            lambda loop, ctx: events.append(ctx.get('message', '')))
        try:
            with contextlib.redirect_stdout(captures):
                task = asyncio.create_task(supervise([stubborn()]))
                await ready.wait()
                task.cancel()
                await asyncio.wait({task}, timeout=8.0)
                self.assertTrue(task.done(), 'bounded release must return')
                stop.set()
                # wait() 不取异常:取回责任必须在 supervisor,不得由本用例代取。
                await asyncio.wait({children['child']}, timeout=2.0)
                child = children.pop('child')
                del task, child
                gc.collect()
                await asyncio.sleep(0)
                gc.collect()
            self.assertEqual(events, [],
                             'SUPERVISOR_STOP_DROPS_CHILD_EXCEPTION_RETRIEVAL')
            logged = captures.getvalue()
            self.assertIn('still running after 3 bounded cancels', logged)
            self.assertIn('SanitizedFixtureError', logged)
            self.assertNotIn('offline-late-marker', logged)
        finally:
            stop.set()
            child = children.get('child')
            if child is not None and not child.done():
                await asyncio.wait({child}, timeout=2.0)
            loop.set_exception_handler(prior)

    async def test_second_parent_cancel_during_cleanup_still_retrieves_child(self):
        """RR4-2:清理等待中再次父取消,不得漏取子任务终态。

        首次父取消进入 supervise 清理并取消子任务,子任务停在自己的清理 finally。
        第二次父取消打断有界 asyncio.wait,使其晚于该 await 的登记分支被跳过;
        终态取回回调必须已在任何可被取消的 await 之前登记,子任务稍后抛出的异常
        仍被取回并按类型名消毒。修前红(SECOND_PARENT_CANCEL_DROPS_CHILD_TERMINAL_RETRIEVAL)、
        修后绿;真 3.10 与 3.12 均跑。
        """
        ready = asyncio.Event()
        cleaning = asyncio.Event()
        finish = asyncio.Event()
        children = []
        events = []
        capture = io.StringIO()
        loop = asyncio.get_running_loop()
        prior = loop.get_exception_handler()

        class FixtureCleanupError(Exception):
            pass

        async def child():
            ready.set()
            try:
                await asyncio.Event().wait()
            finally:
                cleaning.set()
                await finish.wait()
                raise FixtureCleanupError('DO-NOT-LOG-BODY')

        async def owned():
            children.append(asyncio.current_task())
            await child()

        loop.set_exception_handler(
            lambda loop, ctx: events.append(ctx.get('message', '')))
        try:
            with contextlib.redirect_stdout(capture):
                parent = asyncio.create_task(supervise([owned()]))
                await ready.wait()
                parent.cancel('first-parent-stop')
                await cleaning.wait()
                parent.cancel('second-parent-stop')
                await asyncio.gather(parent, return_exceptions=True)
                finish.set()
                await asyncio.wait(children, timeout=2.0)
                children.clear()
                del parent
                gc.collect()
                await asyncio.sleep(0)
                gc.collect()
            self.assertEqual(events, [],
                             'SECOND_PARENT_CANCEL_DROPS_CHILD_TERMINAL_RETRIEVAL')
            self.assertIn('FixtureCleanupError', capture.getvalue())
            self.assertNotIn('DO-NOT-LOG-BODY', capture.getvalue())
        finally:
            finish.set()
            for task in children:
                if not task.done():
                    task.cancel()
            if children:
                await asyncio.gather(*children, return_exceptions=True)
            loop.set_exception_handler(prior)


if __name__ == "__main__":
    unittest.main(verbosity=2)
