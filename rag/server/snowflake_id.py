import time
import threading


class SnowflakeGenerator:
    """
    雪花ID生成器实现

    64位ID结构:
    - 1位符号位（始终为0）
    - 41位时间戳（毫秒级，可使用约69年）
    - 5位数据中心ID（最大支持32个数据中心）
    - 5位机器ID（每个数据中心最大支持32台机器）
    - 12位序列号（每毫秒内最多生成4096个ID）
    """

    def __init__(self, datacenter_id, worker_id, epoch=1609459200000):
        """
        初始化生成器

        :param datacenter_id: 数据中心ID (0-31)
        :param worker_id: 机器ID (0-31)
        :param epoch: 起始时间戳（毫秒），默认2021-01-01 00:00:00
        """
        # 校验参数范围
        if datacenter_id < 0 or datacenter_id > 31:
            raise ValueError("数据中心ID必须在0-31之间")
        if worker_id < 0 or worker_id > 31:
            raise ValueError("机器ID必须在0-31之间")

        self.datacenter_id = datacenter_id
        self.worker_id = worker_id
        self.epoch = epoch  # 起始时间戳

        # 位移量定义
        self.worker_id_bits = 5
        self.datacenter_id_bits = 5
        self.sequence_bits = 12

        # 最大取值计算
        self.max_worker_id = -1 ^ (-1 << self.worker_id_bits)
        self.max_datacenter_id = -1 ^ (-1 << self.datacenter_id_bits)
        self.sequence_mask = -1 ^ (-1 << self.sequence_bits)

        # 位移偏移量计算
        self.worker_id_shift = self.sequence_bits
        self.datacenter_id_shift = self.sequence_bits + self.worker_id_bits
        self.timestamp_shift = (
            self.sequence_bits + self.worker_id_bits + self.datacenter_id_bits
        )

        # 初始化序列号和最后时间戳
        self.last_timestamp = -1
        self.sequence = 0

        # 线程锁，确保多线程安全
        self.lock = threading.Lock()

    def _get_current_timestamp(self):
        """获取当前毫秒级时间戳"""
        return int(time.time() * 1000)

    def _wait_for_next_millisecond(self, last_timestamp):
        """等待到下一毫秒"""
        timestamp = self._get_current_timestamp()
        while timestamp <= last_timestamp:
            timestamp = self._get_current_timestamp()
        return timestamp

    def generate_id(self) -> int:
        """生成一个雪花ID"""
        with self.lock:  # 确保线程安全
            timestamp = self._get_current_timestamp()

            # 如果当前时间小于上一次生成ID的时间，说明系统时钟回退
            if timestamp < self.last_timestamp:
                raise RuntimeError(
                    f"系统时钟回退，拒绝生成ID。时间差: {self.last_timestamp - timestamp}毫秒"
                )

            # 如果是同一毫秒，序列号自增
            if timestamp == self.last_timestamp:
                self.sequence = (self.sequence + 1) & self.sequence_mask
                # 如果序列号溢出，等待到下一毫秒
                if self.sequence == 0:
                    timestamp = self._wait_for_next_millisecond(self.last_timestamp)
            else:
                # 新的毫秒，序列号重置为0
                self.sequence = 0

            # 更新最后时间戳
            self.last_timestamp = timestamp

            # 组合生成64位ID
            snowflake_id = (
                ((timestamp - self.epoch) << self.timestamp_shift)
                | (self.datacenter_id << self.datacenter_id_shift)
                | (self.worker_id << self.worker_id_shift)
                | self.sequence
            )

            return snowflake_id


# 使用示例
if __name__ == "__main__":
    # 初始化生成器，指定数据中心ID和机器ID
    generator = SnowflakeGenerator(datacenter_id=1, worker_id=1)

    # 生成10个ID并打印
    for _ in range(10):
        snowflake_id = generator.generate_id()
        print(f"生成的雪花ID: {snowflake_id}")
        # 可以短暂休眠，观察ID变化
        time.sleep(0.001)
