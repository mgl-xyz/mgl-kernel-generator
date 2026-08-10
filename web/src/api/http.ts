import axios from 'axios';
import { ElMessage } from 'element-plus';

const http = axios.create({ baseURL: '', timeout: 60000 });

http.interceptors.response.use(
  (res) => {
    const d = res.data;
    if (res.config.responseType === 'blob') {
      return res;
    }
    if (d.r_code && d.r_code !== 200) {
      ElMessage.error(d.r_data || d.r_msg || '请求失败');
      return Promise.reject(d);
    }
    return d;
  },
  (err) => {
    ElMessage.error(err.message || '网络错误');
    return Promise.reject(err);
  }
);

export default http;

export function downloadZip(url: string, filename = 'code.zip') {
  return http.get(url, { responseType: 'blob' }).then((res) => {
    const blob = new Blob([res.data]);
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    a.click();
    URL.revokeObjectURL(a.href);
  });
}
