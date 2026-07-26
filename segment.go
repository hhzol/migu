package main


import (
	"io"
	"net/http"
)


func proxySegment(
	w http.ResponseWriter,
	r *http.Request,
){

	raw :=
		r.URL.Query().Get("url")


	if raw==""{

		http.Error(
			w,
			"empty url",
			400,
		)

		return

	}



	req,err :=
		http.NewRequest(
			"GET",
			raw,
			nil,
		)


	if err!=nil{

		http.Error(
			w,
			err.Error(),
			500,
		)

		return

	}



	req.Header.Set(
		"User-Agent",
		"okhttp/4.9.3",
	)


	req.Header.Set(
		"Referer",
		"https://m.miguvideo.com/",
	)



	resp,err :=
		http.DefaultClient.Do(req)


	if err!=nil{

		http.Error(
			w,
			err.Error(),
			500,
		)

		return

	}


	defer resp.Body.Close()



	w.Header().Set(
		"Content-Type",
		resp.Header.Get(
			"Content-Type",
		),
	)



	io.Copy(
		w,
		resp.Body,
	)

}
