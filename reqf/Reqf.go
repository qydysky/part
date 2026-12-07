package part

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	flate "compress/flate"
	gzip "compress/gzip"

	"github.com/dustin/go-humanize"
	br "github.com/qydysky/brotli"
	pe "github.com/qydysky/part/errors/v2"
	pio "github.com/qydysky/part/io"
	prand "github.com/qydysky/part/rand"
	// "encoding/binary"
)

type Rval struct {
	Method string
	Url    string

	PostStr    string
	PostByt    []byte
	PostReader io.Reader

	Proxy string
	Retry int
	// Millisecond，总体请求超时，context.DeadlineExceeded，IsTimeout()==true
	Timeout int
	// Millisecond，Retry重试间隔
	SleepTime int
	// Millisecond，空闲连接释放，默认1min
	IdleConnTimeout int
	// Millisecond，无响应超时，ErrClientDo，IsTimeout()==true
	ResponseHeaderTimeout int
	// Millisecond，拷贝响应超时，ErrCopyRes
	CopyResponseTimeout int
	JustResponseCode    bool
	NoResponse          bool
	Async               bool
	// 当Proxy为空时，默认使用系统配置的代理，将此配置设为true禁用系统代理
	DisableSystemProxy bool
	Cookies            []*http.Cookie
	Ctx                context.Context

	// 预分配响应长度，若合理设置，将可以节约内存
	ResponsePreCap int

	SaveToPath string

	// 为避免write阻塞导致panic，请使用此项目io包中的NewPipe()，或在ctx done时，自行关闭pipe writer reader
	//
	// when ctx done, Read/Write will return io.ErrClosedPipe
	SaveToPipe *pio.IOpipe

	RawPipe *RawReqRes

	Header map[string]string
}

const (
	defaultUA     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.0.0 Safari/537.36"
	defaultAccept = `text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8`
	free          = iota
	running
)

var (
	ActReq = pe.Action[struct {
		ErrEmptyUrl         pe.Error
		ErrCantRetry        pe.Error
		ErrNewRequest       pe.Error
		ErrClientDo         pe.Error
		ErrResponFileCreate pe.Error
		ErrCopyRes          pe.Error
		ErrPostStrOrRawPipe pe.Error
		ErrNoDate           pe.Error
	}](`ActReq`)
)

type Req struct {
	UsedTime           time.Duration
	response           *http.Response
	state              atomic.Int32
	client             *http.Client
	reqProxy           string
	disableSystemProxy bool
	responFile         *os.File
	responBuf          *bytes.Buffer
	reqBody            io.Reader
	allTO              *time.Timer
	rwTO               *time.Timer
	err                error
	callTree           string
	copyResBuf         []byte
	brR                *br.Reader
	gzR                *gzip.Reader
	l                  sync.RWMutex
}

func New() (t *Req) {
	t = new(Req)
	t.state.Store(free)
	return
}

// Must call Fin()
func (t *Req) Reqf(val Rval) error {
	for !t.state.CompareAndSwap(free, running) {
		time.Sleep(time.Millisecond)
	}

	t.l.Lock()
	if ctx, cancel, e := t.prepare(&val); e != nil {
		return e
	} else if !val.Async {
		// 同步
		t.reqfM(ctx, cancel, val)
		return t.Wait()
	} else {
		//异步
		go t.reqfM(ctx, cancel, val)
	}

	return nil
}

func (t *Req) ResStatusCode() (code int) {
	t.l.RLock()
	defer t.l.RUnlock()
	if t.response == nil {
		return 0
	}
	return t.response.StatusCode
}

func (t *Req) ResHeader() http.Header {
	t.l.RLock()
	defer t.l.RUnlock()
	if t.response == nil {
		return nil
	}
	return t.response.Header.Clone()
}

func (t *Req) ResCookies(f func(cs []*http.Cookie) error) error {
	t.l.RLock()
	defer t.l.RUnlock()
	if t.response == nil {
		return nil
	}
	return f(t.response.Cookies())
}

func (t *Req) Response(f func(r *http.Response) error) error {
	t.l.RLock()
	defer t.l.RUnlock()

	return f(t.response)
}

func (t *Req) Respon(f func(b []byte) error) error {
	t.l.RLock()
	defer t.l.RUnlock()

	return f(t.responBuf.Bytes())
}

func RequestMarshal(f func(v any) ([]byte, error), v any) (data []byte) {
	data, _ = f(v)
	return
}

func (t *Req) ResponUnmarshal(f func(b []byte, v any) error, v any) error {
	t.l.RLock()
	defer t.l.RUnlock()

	return f(t.responBuf.Bytes(), v)
}

func (t *Req) Fin() {
	for !t.state.CompareAndSwap(running, free) {
		time.Sleep(time.Millisecond)
	}
}

// f is response reader
//
// such as Rval.SaveToPipe.Read,Rval.RawPipe.ResRead
func ResponSSE(f func([]byte) (int, error)) iter.Seq[func(key []byte) (val []byte)] {
	return func(yield func(func(key []byte) (val []byte)) bool) {
		var b = make([]byte, 1)
		var lastb byte
		var buf bytes.Buffer
		for {
			if _, e := f(b); e != nil {
				break
			} else {
				if lastb == '\n' && b[0] == '\n' {
					if !yield(func(key []byte) (val []byte) {
						tmp := buf.Bytes()
						if i := bytes.Index(tmp, key); i != -1 {
							if j := bytes.Index(tmp[i+len(key):], []byte{'\n'}); j != -1 {
								return tmp[i+len(key) : i+len(key)+j]
							} else {
								return tmp[i+len(key):]
							}
						}
						return
					}) {
						break
					}
					buf.Reset()
				} else {
					buf.WriteByte(b[0])
				}
				lastb = b[0]
			}
		}
	}
}

func (t *Req) reqfM(ctx context.Context, ctxf1 context.CancelCauseFunc, val Rval) {
	defer func() {
		t.UsedTime = time.Since(time.Now())
		t.l.Unlock()
	}()

	for i := 0; i <= val.Retry; i++ {
		t.err = t.prepareRes()
		if t.err != nil {
			break
		}
		t.err = t.reqf(ctx, val)
		if t.err == nil || IsCancel(t.err) {
			break
		}
		if val.SleepTime != 0 {
			time.Sleep(time.Duration(val.SleepTime * int(time.Millisecond)))
		}
	}

	ctxf1(nil)
	t.clean(&val)
}

func (t *Req) reqf(ctx context.Context, val Rval) (err error) {
	req, e := http.NewRequestWithContext(ctx, val.Method, val.Url, t.reqBody)
	if e != nil {
		return pe.Join(ActReq.ErrNewRequest, e)
	}

	for _, v := range val.Cookies {
		req.AddCookie(v)
	}

	for k, v := range val.Header {
		req.Header.Set(k, v)
	}

	if len(val.PostStr) > 0 {
		if _, ok := req.Header["Content-Type"]; !ok {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}
	if _, ok := req.Header["Accept"]; !ok {
		req.Header.Set("Accept", defaultAccept)
	}
	if _, ok := req.Header["Connection"]; !ok {
		req.Header.Set("Connection", "keep-alive")
	}
	if _, ok := req.Header["Accept-Encoding"]; !ok {
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	}
	if val.SaveToPath != "" || val.SaveToPipe != nil {
		req.Header.Set("Accept-Encoding", "identity")
	}
	if _, ok := req.Header["User-Agent"]; !ok {
		req.Header.Set("User-Agent", defaultUA)
	}

	resp, e := t.client.Do(req)

	if e != nil {
		return pe.Join(ActReq.ErrClientDo, e)
	}
	defer resp.Body.Close()

	if v, ok := val.Header["Connection"]; ok && strings.ToLower(v) != "keep-alive" {
		defer t.client.CloseIdleConnections()
	}

	t.response = resp

	if val.JustResponseCode {
		return
	}

	if resp.StatusCode >= 400 {
		err = fmt.Errorf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	var ws []io.Writer
	if val.SaveToPath != "" {
		t.responFile, e = os.Create(val.SaveToPath)
		if e != nil {
			t.responFile.Close()
			return pe.Join(err, ActReq.ErrResponFileCreate, e)
		}
		ws = append(ws, t.responFile)
	}
	if val.SaveToPipe != nil {
		ws = append(ws, val.SaveToPipe)
	}
	if val.RawPipe != nil {
		ws = append(ws, val.RawPipe)
	}
	if !val.NoResponse {
		ws = append(ws, t.responBuf)
	}

	var resReadCloser = resp.Body
	if compress_type := resp.Header[`Content-Encoding`]; len(compress_type) != 0 {
		switch compress_type[0] {
		case `br`:
			if t.brR == nil {
				t.brR = br.NewReader(resp.Body)
			} else {
				_ = t.brR.Reset(resp.Body)
			}
			resReadCloser = pio.RWC{R: t.brR.Read}
		case `gzip`:
			if t.gzR == nil {
				t.gzR, _ = gzip.NewReader(resp.Body)
			} else {
				_ = t.gzR.Reset(resp.Body)
			}
			resReadCloser = t.gzR
		case `deflate`:
			resReadCloser = flate.NewReader(resp.Body)
		default:
		}
	}

	// io copy
	{
		rwTODra := time.Duration(val.CopyResponseTimeout) * time.Millisecond
		w := io.MultiWriter(ws...)
		for {
			if rwTODra > 0 {
				t.rwTO.Reset(rwTODra)
			}
			n, e := resReadCloser.Read(t.copyResBuf)
			if n != 0 {
				if rwTODra > 0 {
					t.rwTO.Reset(rwTODra)
				}
				n, e := w.Write(t.copyResBuf[:n])
				if n == 0 && e != nil {
					if !errors.Is(e, io.EOF) {
						err = pe.Join(err, e)
					}
					break
				}
			} else if e != nil {
				if !errors.Is(e, io.EOF) {
					err = pe.Join(err, e)
				}
				break
			}
		}
		t.rwTO.Stop()
	}

	t.response.Body = io.NopCloser(t.responBuf)
	resp.Body.Close()
	return
}

func (t *Req) Wait() (err error) {
	t.l.RLock()
	err = t.err
	t.l.RUnlock()
	return
}

func (t *Req) Close() { t.Cancel() }

// Deprecated: use rval.Ctx.Cancle
func (t *Req) Cancel() {
}

func (t *Req) IsLive() bool {
	return t.state.Load() == running
}

func (t *Req) prepareRes() (e error) {
	t.responBuf.Reset()
	t.response = nil
	t.err = nil

	if seeker, ok := t.reqBody.(io.Seeker); ok {
		_, e = seeker.Seek(0, io.SeekStart)
	}
	return
}

func (t *Req) prepare(val *Rval) (ctx1 context.Context, ctxf1 context.CancelCauseFunc, e error) {
	if val.Url == "" {
		e = ActReq.ErrEmptyUrl
		return
	}
	if len(val.PostStr) > 0 && val.RawPipe != nil {
		e = ActReq.ErrPostStrOrRawPipe
		return
	}
	if val.Retry != 0 && val.RawPipe != nil {
		e = ActReq.ErrCantRetry
		return
	}
	t.UsedTime = 0
	t.responFile = nil
	t.callTree = ""
	for i := 2; true; i++ {
		if pc, file, line, ok := runtime.Caller(i); !ok {
			break
		} else {
			t.callTree += fmt.Sprintf("call by %s\n\t%s:%d\n", runtime.FuncForPC(pc).Name(), file, line)
		}
	}
	if cap(t.copyResBuf) == 0 {
		t.copyResBuf = make([]byte, humanize.KByte*4)
	} else {
		t.copyResBuf = t.copyResBuf[:cap(t.copyResBuf)]
	}
	if t.client == nil {
		t.client = &http.Client{}
	}

	// 传输参数是否需要(重新)初始化
	var initTransport bool
	if t.client.Transport == nil {
		initTransport = true
	} else if httpTransport, ok := t.client.Transport.(*http.Transport); !ok {
		initTransport = true
	} else if val.IdleConnTimeout > 0 && int64(val.IdleConnTimeout) != httpTransport.IdleConnTimeout.Milliseconds() {
		initTransport = true
	} else if val.ResponseHeaderTimeout > 0 && int64(val.ResponseHeaderTimeout) != httpTransport.ResponseHeaderTimeout.Milliseconds() {
		initTransport = true
	} else if t.reqProxy != val.Proxy {
		initTransport = true
	} else if t.disableSystemProxy != val.DisableSystemProxy {
		initTransport = true
	}
	if initTransport {
		t.client.Transport = http.DefaultTransport.(*http.Transport).Clone()
		t.disableSystemProxy = val.DisableSystemProxy
		if val.Proxy != "" {
			t.reqProxy = val.Proxy
			t.client.Transport.(*http.Transport).Proxy = func(_ *http.Request) (*url.URL, error) {
				return url.Parse(val.Proxy)
			}
		} else if val.DisableSystemProxy {
			t.client.Transport.(*http.Transport).Proxy = nil
		}
		if val.IdleConnTimeout > 0 {
			t.client.Transport.(*http.Transport).IdleConnTimeout = time.Duration(val.IdleConnTimeout) * time.Millisecond
		}
		if val.ResponseHeaderTimeout > 0 {
			t.client.Transport.(*http.Transport).ResponseHeaderTimeout = time.Duration(val.ResponseHeaderTimeout) * time.Millisecond
		}
	}
	if val.Ctx == nil {
		val.Ctx = context.Background()
	}
	if val.SaveToPipe != nil {
		val.SaveToPipe.WithCtx(val.Ctx, false)
	}
	if val.RawPipe != nil {
		val.RawPipe.WithCtx(val.Ctx)
	}

	if val.Method == "" {
		if len(val.PostStr) > 0 || len(val.PostByt) > 0 || val.PostReader != nil || val.RawPipe != nil {
			val.Method = "POST"
		} else if val.JustResponseCode {
			val.Method = "OPTIONS"
		} else {
			val.Method = "GET"
		}
	}
	if val.RawPipe != nil {
		t.reqBody = val.RawPipe
	} else if len(val.PostStr) > 0 {
		t.reqBody = strings.NewReader(val.PostStr)
	} else if len(val.PostByt) > 0 {
		t.reqBody = bytes.NewReader(val.PostByt)
	} else if val.PostReader != nil {
		t.reqBody = val.PostReader
	} else {
		t.reqBody = nil
	}
	if t.responBuf == nil {
		t.responBuf = new(bytes.Buffer)
	}
	t.responBuf.Reset()
	if val.ResponsePreCap > 0 {
		t.responBuf.Grow(val.ResponsePreCap)
	}
	{
		var (
			ctx    context.Context
			cancel context.CancelCauseFunc
		)
		if val.Ctx != nil {
			ctx = val.Ctx
		} else {
			ctx = context.Background()
		}
		ctx1, cancel = context.WithCancelCause(ctx)
		if val.Timeout > 0 {
			if t.allTO == nil {
				t.allTO = time.NewTimer(time.Duration(val.Timeout) * time.Millisecond)
			}
			t.allTO.Reset(time.Duration(val.Timeout) * time.Millisecond)
			ctxf1 = func(cause error) {
				cancel(cause)
				t.allTO.Stop()
			}
			go func() {
				select {
				case <-t.allTO.C:
					ctxf1(context.DeadlineExceeded)
				case <-ctx1.Done():
				}
			}()
		} else {
			ctxf1 = cancel
		}
	}
	if t.rwTO == nil {
		t.rwTO = time.NewTimer(time.Duration(val.CopyResponseTimeout) * time.Millisecond)
	}
	t.rwTO.Stop()
	if val.CopyResponseTimeout > 0 {
		go func() {
			select {
			case <-t.rwTO.C:
				ctxf1(ActReq.ErrCopyRes)
			case <-ctx1.Done():
			}
		}()
	}
	return
}

func (t *Req) clean(val *Rval) {
	if t.responFile != nil {
		t.responFile.Close()
	}
	if val.SaveToPipe != nil {
		val.SaveToPipe.Close()
	}
	if val.RawPipe != nil {
		val.RawPipe.ReqClose()
		val.RawPipe.ResClose()
	}
}

func IsTimeout(e error) bool {
	if errors.Is(e, context.DeadlineExceeded) {
		return true
	}
	if net_err, ok := e.(net.Error); ok && net_err.Timeout() {
		return true
	}
	if os.IsTimeout(e) {
		return true
	}
	return false
}

func IsCancel(e error) bool {
	return errors.Is(e, context.Canceled)
}

func ToForm(m map[string]string) (postStr string, contentType string) {
	var buf strings.Builder
	sign := prand.Rand[string](prand.TypeNum|prand.TypeLow|prand.TypeUpp, 30)
	for k, v := range m {
		buf.WriteString(`-----------------------------` + sign + "\n")
		buf.WriteString(`Content-Disposition: form-data; name="` + k + `"` + "\n\n")
		buf.WriteString(v + "\n")
	}
	buf.WriteString(`-----------------------------` + sign + `--`)
	return buf.String(), `multipart/form-data; boundary=---------------------------` + sign
}

func ResDate(res *http.Response) (time.Time, error) {
	if res == nil {
		return time.Time{}, ActReq.ErrNoDate
	} else if date := res.Header.Get("date"); date != `` {
		return time.Parse(time.RFC1123, date)
	} else {
		return time.Time{}, ActReq.ErrNoDate
	}
}
