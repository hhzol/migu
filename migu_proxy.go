package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
)



// 
func rewriteM3U8(
	body string,
	base string,
) string {


	lines :=
		strings.Split(
			body,
			"\n",
		)


	baseURL,err :=
		url.Parse(
			base,
		)


	if err != nil {

		return body

	}



	for i,line :=
		range lines {


		line =
			strings.TrimSpace(
				line,
			)


		// 
		if line=="" ||
			strings.HasPrefix(
				line,
				"#",
			){

			continue

		}



		u,err :=
			baseURL.Parse(
				line,
			)


		if err!=nil {

			continue

		}



		lines[i] =
			"/m3u8?url=" +
			url.QueryEscape(
				u.String(),
			)

	}



	return strings.Join(
		lines,
		"\n",
	)

}





func proxyPlaylist(
	w http.ResponseWriter,
	r *http.Request,
){


	rawURL :=
		r.URL.Query().Get("url")



	if rawURL=="" {


		http.Error(
			w,
			"missing url",
			400,
		)

		return

	}




	u,err :=
		url.QueryUnescape(
			rawURL,
		)



	if err!=nil {


		http.Error(
			w,
			err.Error(),
			500,
		)

		return

	}




	client :=
		&http.Client{


			CheckRedirect:
			func(
				req *http.Request,
				via []*http.Request,
			) error {


				return http.ErrUseLastResponse

			},
		}




	req,err :=
		http.NewRequest(
			"GET",
			u,
			nil,
		)



	if err!=nil {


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
		client.Do(
			req,
		)



	if err!=nil {


		http.Error(
			w,
			err.Error(),
			500,
		)

		return

	}



	defer resp.Body.Close()



	//---------------------------------
	// dispose 302 redirect
	//---------------------------------

	location :=
		resp.Header.Get(
			"Location",
		)



	if location!="" {


		req2,err :=
			http.NewRequest(
				"GET",
				location,
				nil,
			)



		if err!=nil {


			http.Error(
				w,
				err.Error(),
				500,
			)

			return

		}




		req2.Header.Set(
			"User-Agent",
			"okhttp/4.9.3",
		)


		req2.Header.Set(
			"Referer",
			"https://m.miguvideo.com/",
		)



		resp2,err :=
			client.Do(
				req2,
			)



		if err!=nil {


			http.Error(
				w,
				err.Error(),
				500,
			)

			return

		}



		defer resp2.Body.Close()



		body,err :=
			io.ReadAll(
				resp2.Body,
			)



		if err!=nil {


			http.Error(
				w,
				err.Error(),
				500,
			)

			return

		}



		result :=
			rewriteM3U8(
				string(body),
				location,
			)



		w.Header().Set(
			"Content-Type",
			"application/vnd.apple.mpegurl",
		)



		w.Write(
			[]byte(result),
		)



		return

	}





	//---------------------------------
	// no 302 redirect to m3u8
	//---------------------------------


	body,err :=
		io.ReadAll(
			resp.Body,
		)



	if err!=nil {


		http.Error(
			w,
			err.Error(),
			500,
		)

		return

	}




	result :=
		rewriteM3U8(
			string(body),
			u,
		)



	w.Header().Set(
		"Content-Type",
		"application/vnd.apple.mpegurl",
	)



	w.Write(
		[]byte(result),
	)


}