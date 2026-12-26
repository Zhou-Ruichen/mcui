import { Form, Input, InputNumber, Select, Switch, Tooltip } from 'antd';
import { QuestionCircleOutlined } from '@ant-design/icons';
import { useI18n } from './i18n';
import type { TsubasaRelease } from './tsubasa';

export default function TsubasaFields({ release }: { release: TsubasaRelease }) {
  const { generation, autoObfs } = release;
  const { tx } = useI18n();
  const streams = Form.useWatch(['tsubasa', 'streams']);
  const fec = Form.useWatch(['tsubasa', 'fec']);
  const look = Form.useWatch(['tsubasa', 'look']);
  const quic = autoObfs && look === 'quic';
  return (
    <>
      <div className="mcui-form-grid-2">
        <Form.Item
          name={['tsubasa', 'tunAddr']}
          label={tx('服务端 TUN 地址 (IPv4 CIDR)', 'Server TUN address (IPv4 CIDR)')}
          extra={tx('使用私有子网内的主机地址，前缀 /8 至 /30', 'Use a host in a private subnet, prefix /8 to /30')}
          rules={[{ required: true, whitespace: true, message: tx('请输入 TUN 地址', 'Enter a TUN address') }]}
        >
          <Input className="mono" placeholder="10.9.0.1/24" />
        </Form.Item>
        <Form.Item
          name={['tsubasa', 'portEnd']}
          label={tx('UDP 结束端口', 'UDP end port')}
          extra={tx('留空或 0 使用单端口，范围最多 64 个端口', 'Blank or 0 for one port; up to 64 ports per range')}
          dependencies={['port']}
          rules={[({ getFieldValue }) => ({
            async validator(_, end?: number) {
              const start = getFieldValue('port');
              if (end && (end < start || end - start >= 64)) {
                throw new Error(tx('结束端口必须在起始端口至起始端口 + 63 之间', 'End port must be between the start port and start port + 63'));
              }
            },
          })]}
        >
          <InputNumber min={0} max={65535} precision={0} style={{ width: '100%' }} />
        </Form.Item>
      </div>
      <div className="mcui-switch-grid" style={{ marginBottom: 14 }}>
        <div className="mcui-switch-tile">
          <span className="mcui-switch-tile-label">{tx('网关模式 (Gateway)', 'Gateway')}</span>
          <Form.Item name={['tsubasa', 'gateway']} valuePropName="checked">
            <Switch size="small" />
          </Form.Item>
        </div>
        <div className="mcui-switch-tile">
          <span className="mcui-switch-tile-label">{tx('流模式 (Streams)', 'Streams')}</span>
          <Form.Item name={['tsubasa', 'streams']} valuePropName="checked">
            <Switch size="small" />
          </Form.Item>
        </div>
        <div className="mcui-switch-tile">
          <span className="mcui-switch-tile-label">{tx('前向纠错 (FEC)', 'FEC')}</span>
          <Form.Item name={['tsubasa', 'fec']} valuePropName="checked">
            <Switch size="small" />
          </Form.Item>
        </div>
        <div className="mcui-switch-tile">
          <span className="mcui-switch-tile-label">
            {tx('混合重传 (HARQ)', 'HARQ')}{' '}
            <Tooltip title={tx('仅在开启 FEC 时生效', 'Requires FEC')}>
              <QuestionCircleOutlined style={{ color: 'var(--mcui-text-secondary)', fontSize: 12 }} />
            </Tooltip>
          </span>
          <Form.Item name={['tsubasa', 'harq']} valuePropName="checked">
            <Switch size="small" disabled={fec === false} />
          </Form.Item>
        </div>
        {!quic && (
          <div className="mcui-switch-tile">
            <span className="mcui-switch-tile-label">{autoObfs ? tx('客户端混淆', 'Client obfuscation') : tx('混淆 (Obfs)', 'Obfuscation')}</span>
            <Form.Item name={['tsubasa', 'obfs']} valuePropName="checked">
              <Switch size="small" />
            </Form.Item>
          </div>
        )}
        {streams !== false && (
          <div className="mcui-switch-tile">
            <span className="mcui-switch-tile-label">{tx('流尾包修复', 'Stream tail repair')}</span>
            <Form.Item name={['tsubasa', 'tailRepair']} valuePropName="checked">
              <Switch size="small" />
            </Form.Item>
          </div>
        )}
        {autoObfs && streams !== false && (
          <div className="mcui-switch-tile">
            <span className="mcui-switch-tile-label">{tx('客户端 UDP 走流', 'UDP over streams')}</span>
            <Form.Item name={['tsubasa', 'streamsUdp']} valuePropName="checked">
              <Switch size="small" />
            </Form.Item>
          </div>
        )}
        {generation >= 300 && (
          <div className="mcui-switch-tile">
            <span className="mcui-switch-tile-label">
              {tx('允许客户端互访', 'Allow peer traffic')}{' '}
              <Tooltip title={tx('允许同一入站的客户端通过隧道互访，默认隔离', 'Allow clients on this inbound to reach each other. Isolated by default.')}>
                <QuestionCircleOutlined style={{ color: 'var(--mcui-text-secondary)', fontSize: 12 }} />
              </Tooltip>
            </span>
            <Form.Item name={['tsubasa', 'clientToClient']} valuePropName="checked">
              <Switch size="small" />
            </Form.Item>
          </div>
        )}
        {generation >= 310 && (
          <div className="mcui-switch-tile">
            <span className="mcui-switch-tile-label">
              {tx('本地控制接口', 'Local control API')}{' '}
              <Tooltip title={tx('仅在节点内核目录创建 control.sock，不开放 TCP 端口', 'Creates control.sock in the node core directory. No TCP port is exposed.')}>
                <QuestionCircleOutlined style={{ color: 'var(--mcui-text-secondary)', fontSize: 12 }} />
              </Tooltip>
            </span>
            <Form.Item name={['tsubasa', 'control']} valuePropName="checked">
              <Switch size="small" />
            </Form.Item>
          </div>
        )}
      </div>
      <div className="mcui-form-grid-2">
        <Form.Item name={['tsubasa', 'idle']} label={tx('会话空闲超时', 'Session idle timeout')}>
          <Input placeholder="2m" />
        </Form.Item>
        <Form.Item name={['tsubasa', 'maxRate']} label={tx('流速率上限', 'Max stream rate')}>
          <Input disabled={streams === false} placeholder={tx('如 100M，留空不限', 'e.g. 100M, blank for no limit')} />
        </Form.Item>
        <Form.Item name={['tsubasa', 'reorderHold']} label={tx('乱序等待时间', 'Reorder hold')} tooltip={tx('等待丢失数据包的时长，留空使用默认值 40ms', 'How long to wait for missing packets. Default: 40ms.')}>
          <Input placeholder="40ms" />
        </Form.Item>
        {generation >= 310 && (
          <>
            <Form.Item name={['tsubasa', 'reorderDepth']} label={tx('乱序缓冲深度', 'Reorder depth')} tooltip={tx('最多暂存的包数，0 使用默认值 256', 'Packets to hold. 0 uses the default of 256.')}>
              <InputNumber min={0} max={65536} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name={['tsubasa', 'connWindow']} label={tx('每客户端流窗口', 'Stream window per client')} tooltip={tx('仅流模式生效。整数加 K、M 或 G，范围 256K 至 1024G', 'Streams only. Integer with K, M or G, from 256K to 1024G.')}>
              <Input disabled={streams === false} placeholder={autoObfs ? tx('自动，最多 64M', 'Auto, up to 64M') : '32M'} />
            </Form.Item>
          </>
        )}
        {generation >= 300 && (
          <Form.Item name={['tsubasa', 'tunAddr6']} label={tx('隧道 IPv6 地址', 'Tunnel IPv6 address')} tooltip={tx('可选，填写 /64 至 /120 的 ULA 主机地址。启用后需重新下载客户端 TOML。', 'Optional ULA host with /64 to /120 prefix. Download the client TOML again after enabling.')}>
            <Input className="mono" placeholder="fd09::1/64" />
          </Form.Item>
        )}
        {fec !== false && (
          <>
            <Form.Item name={['tsubasa', 'fecGen']} label={tx('FEC 每组包数', 'FEC group size')}>
              <InputNumber min={1} max={1024} precision={0} placeholder="16" style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name={['tsubasa', 'fecMin']} label={tx('FEC 最少修复包数', 'Minimum FEC repairs')}
              dependencies={[['tsubasa', 'fecGen']]}
              rules={[({ getFieldValue }) => ({
                async validator(_, value?: number) {
                  if (value && value > (getFieldValue(['tsubasa', 'fecGen']) || 16)) {
                    throw new Error(tx('不能超过每组包数', 'Cannot exceed the group size'));
                  }
                },
              })]}
            >
              <InputNumber min={0} max={1024} precision={0} placeholder="0" style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name={['tsubasa', 'fecTarget']} label={tx('FEC 残余丢包率目标', 'FEC residual loss target')}>
              <InputNumber min={0} max={0.999999} step={0.001} placeholder="0.001" style={{ width: '100%' }} />
            </Form.Item>
          </>
        )}
      </div>
      <div className="mcui-form-grid-2">
        <Form.Item name={['tsubasa', 'paths']} label={tx('客户端路径数', 'Client paths')}>
          <InputNumber min={1} max={16} precision={0} style={{ width: '100%' }} />
        </Form.Item>
        {autoObfs && (
          <Form.Item name={['tsubasa', 'look']} label={tx('客户端外观', 'Client look')}>
            <Select options={[
              { value: '', label: tx('按客户端混淆开关', 'Use client obfuscation switch') },
              { value: 'quic', label: 'QUIC' },
            ]} />
          </Form.Item>
        )}
        {quic && (
          <Form.Item name={['tsubasa', 'lookName']} label={tx('HTTP/3 站点域名', 'HTTP/3 hostname')}
            extra={tx('内核可能向该站点转发探测流量，请使用已获授权的站点。', 'The core may forward probes to this site. Use an authorized site.')}
            rules={[{ required: true, whitespace: true, message: tx('请输入域名，不含协议和端口', 'Enter a hostname without scheme or port') }]}
          >
            <Input placeholder="www.example.org" />
          </Form.Item>
        )}
      </div>
      <div style={{ color: 'var(--mcui-text-secondary)', fontSize: 12 }}>
        {autoObfs && tx('服务端自动识别混淆或 QUIC 外观。', 'The server detects obfuscation or the QUIC look automatically. ')}
        {release.linkIP && tx('分享链接包含分配的隧道 IPv4。', 'Links include the assigned tunnel IPv4. ')}
        {tx('修改客户端设置后请重新下载 Yamabiko TOML。', 'Download the Yamabiko TOML again after changing client settings.')}
      </div>
    </>
  );
}
