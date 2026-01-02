package api

import (
    "embed"
    "fmt"
    "strings"
    "net/http"
    "time"
)

//go:embed web
var fs embed.FS

type Service struct {
    FS http.FileSystem
}

func (service *Service) handleHealthz( w http.ResponseWriter, r *http.Request ) {
    fmt.Println("HEALTHZ CALLED")
    return
}

func (service *Service) handleApi( w http.ResponseWriter, r *http.Request ) {
    uripath := r.URL.Path
    command := strings.TrimPrefix( uripath, "/api/" )

    switch command {
    case "healthz": service.handleHealthz( w, r )
    }
}


func (service *Service) ServeHTTP( w http.ResponseWriter, r *http.Request ) {
    uripath := r.URL.Path
    if strings.HasPrefix(uripath,"/api/") {
        service.handleApi( w, r )
        return
    }
    if uripath == "/" { uripath = "/index.html" }
    filepath := "/web" + uripath
    f,err := service.FS.Open( filepath )
    if err != nil {
        fmt.Println( "request '%s'\n", err )
        w.WriteHeader( 500 )
        /* n,_ := */ fmt.Fprintf( w, "<h1>%s</h1>\n", err )
        return
    }
    http.ServeContent( w, r, filepath, time.Now(), f )
}

func Manager() {
    svc := &Service{}
    svc.FS = http.FS(fs)

    err := http.ListenAndServe("0.0.0.0:8080", svc)
    if err != nil { panic(err) }
}
