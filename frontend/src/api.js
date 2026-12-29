// Thin client for the same-origin Go API. Every mutating request carries the
// CSRF header; the session cookie is HttpOnly and never read by script.
export async function api(path, method = 'GET', body, extra) {
  const headers = {'X-SE-Request': 'web'};
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  Object.assign(headers, extra || {});
  const timeout = new AbortController();
  const timer = setTimeout(() => timeout.abort(), 18000);
  try {
    const res = await fetch('/api/v1' + path, {
      method,
      signal: timeout.signal,
      credentials: 'same-origin',
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    let data = {};
    if (res.status !== 204) {
      try { data = await res.json(); }
      catch {
        if (res.ok) throw Object.assign(new Error('Invalid server response'), {code: 'invalid_response'});
      }
    }
    if (!res.ok) {
      const e = new Error(data?.error?.message || ('HTTP ' + res.status));
      e.code = data?.error?.code || '';
      e.status = res.status;
      throw e;
    }
    return data;
  } finally { clearTimeout(timer); }
}

const errorCopy = {
  invalid_response: ['暂时无法确认操作结果，请刷新页面核对。', 'Refresh the page to check the result.'],
  order_unverified: ['订单与所选配置不一致，请刷新后重新核对，暂勿汇款。', 'The order does not match your selection. Refresh and review it before paying.'],
  invalid_input: ['请检查填写的内容。', 'Please check the entered details.'],
  invalid_contact: ['请填写有效的邮箱、手机号或联系方式。', 'Enter a valid email address, phone number or messaging ID.'],
  contact_taken: ['该联系方式已注册，请直接登录。', 'This contact is already registered. Sign in instead.'],
  login_failed: ['联系方式或称呼与注册信息不一致。', 'The contact or name does not match a membership.'],
  rate_limited: ['操作过于频繁，请稍后再试。', 'Too many requests. Please try again shortly.'],
  forbidden: ['当前身份无权执行此操作。', 'Your membership does not allow this.'],
  unauthorized: ['请先登录。', 'Please sign in.'],
  invitations_closed: ['对方暂不接受邀约。', 'This member is not accepting invitations.'],
  already_invited: ['已向该会员发出邀约。', 'An invitation is already open.'],
  cannot_cancel: ['订单已处理，无法取消。', 'This order can no longer be cancelled.'],
  order_decided: ['订单已处理，无法再修改。', 'This order can no longer be changed.'],
  amount_mismatch: ['到账金额与定金单据不一致，请保留回单等候人工核查。', 'The amount does not match the deposit invoice; keep the receipt for manual review.'],
  version_conflict: ['偏好已在别处更新，请刷新后重试。', 'Your preferences changed elsewhere. Refresh and try again.'],
  calibration_not_started: ['定金到账核验后，团队会为您安排神经图谱标定。', 'Calibration opens once your deposit has been verified.'],
  not_found: ['内容不存在或已被移除。', 'This item does not exist or was removed.'],
  slot_taken: ['这个时段刚被预订，请选择其他时间。', 'That time was just booked. Please choose another.'],
  already_booked: ['您已有一个有效预约，请先改期或取消。', 'You already have an active booking. Reschedule or cancel it first.'],
};

export function describeError(t, e) {
  const c = errorCopy[e?.code];
  if (c) return t(c[0], c[1]);
  if (e?.status >= 500) return t('服务暂时不可用，请稍后再试。', 'The service is temporarily unavailable. Please try again later.');
  return t('暂时无法确认操作结果，请刷新页面核对。', 'The result could not be confirmed. Refresh the page to check.');
}

export function mediaURL(id) {
  return '/api/v1/media/' + encodeURIComponent(String(id || ''));
}
