package main

import (
	"time"
)


func getDateString(
	t time.Time,
) string {

	return t.Format(
		"20060102150405",
	)

}



func getBeijingTime() time.Time {

	loc, _ :=
		time.LoadLocation(
			"Asia/Shanghai",
		)

	return time.Now().In(
		loc,
	)

}



func getddCalcu(
	puData string,
	programId string,
	rateType int,
	userID string,
) string {


	if puData == "" ||
		programId == "" {

		return ""

	}



	keys :=
		"cdabyzwxkl"



	words :=
		[]byte{
			'v',
			'a',
			'0',
			'a',
		}



	id :=
		userID



	if id != "" &&
		len(id) > 7 {


		index :=
			id[7] - '0'


		if index < 10 {


			words[0] =
				keys[index]

		}

	}



	if rateType == 2 {

		words[0] =
			'v'

	}



	if len(id) > 3 &&
		len(id) <= 8 {

		words[0] =
			'e'

	}



	date :=
		getDateString(
			getBeijingTime(),
		)



	result :=
		[]byte{}



	for i := 0; i < len(puData)/2; i++ {


		result =
			append(
				result,
				puData[len(puData)-i-1],
			)



		result =
			append(
				result,
				puData[i],
			)



		switch i {


		case 1:


			result =
				append(
					result,
					words[0],
				)



		case 2:


			result =
				append(
					result,
					keys[date[0]-'0'],
				)



		case 3:


			if len(programId) > 6 {


				result =
					append(
						result,
						keys[programId[6]-'0'],
					)

			}



		case 4:


			result =
				append(
					result,
					words[1],
				)


		}

	}



	return string(result)

}





func getddCalcu720p(
	puData string,
	programId string,
) string {


	if puData == "" ||
		programId == "" {

		return ""

	}



	keys :=
		"cdabyzwxkl"



	result :=
		[]byte{}



	date :=
		getDateString(
			getBeijingTime(),
		)



	for i := 0; i < len(puData)/2; i++ {


		result =
			append(
				result,
				puData[len(puData)-i-1],
			)



		result =
			append(
				result,
				puData[i],
			)



		switch i {


		case 1:


			result =
				append(
					result,
					'v',
				)



		case 2:


			result =
				append(
					result,
					keys[date[0]-'0'],
				)



		case 3:


			if len(programId) > 6 {


				result =
					append(
						result,
						keys[programId[6]-'0'],
					)

			}



		case 4:


			result =
				append(
					result,
					'a',
				)


		}

	}



	return string(result)

}