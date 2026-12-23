package fsvar_test

import (
	"errors"
	"fmt"

	"github.com/webitel/engine/pkg/fsvar"
)

func ExampleVariables() {
	vars := fsvar.New(nil)

	if err := vars.AddUser(map[string]string{"order": "42"}); err != nil {
		fmt.Println(err)

		return
	}

	if err := vars.SetSystem("sip_h_X-Webitel-Domain-Id", "1"); err != nil {
		fmt.Println(err)

		return
	}

	s, err := vars.DialString()
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(s)
	// Output: {sip_h_X-Webitel-Domain-Id='1',usr_order='42'}
}

func ExampleVariables_AddUser() {
	vars := fsvar.New(nil)

	err := vars.AddUser(map[string]string{"name": "x',api_on_answer='system id"})

	fmt.Println(errors.Is(err, fsvar.ErrValue))
	fmt.Println(len(vars.Map()))
	// Output:
	// true
	// 0
}

func ExampleVariables_SetConst() {
	vars := fsvar.New(nil)

	if err := vars.SetConst("absolute_codec_string", "PCMA,PCMU"); err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(vars.Map()["absolute_codec_string"])
	_, err := vars.DialString()
	fmt.Println(errors.Is(err, fsvar.ErrValue))
	// Output:
	// PCMA,PCMU
	// true
}

func ExampleNewPolicy() {
	policy, err := fsvar.NewPolicy("customer_id")
	if err != nil {
		fmt.Println(err)

		return
	}

	vars := fsvar.New(policy)
	if err := vars.AddUser(map[string]string{"customer_id": "7", "note": "vip"}); err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(vars.Map())

	_, err = fsvar.NewPolicy("execute_on_answer")
	fmt.Println(errors.Is(err, fsvar.ErrReserved))
	// Output:
	// map[customer_id:7 usr_note:vip]
	// true
}

func ExampleValidateDestination() {
	fmt.Println(fsvar.ValidateDestination("+380501234567"))
	fmt.Println(fsvar.ValidateDestination("100,200"))
	// Output:
	// <nil>
	// invalid destination
}

func ExampleSanitizeName() {
	fmt.Println(fsvar.SanitizeName("Мар'яна"))
	// Output: Марʼяна
}
