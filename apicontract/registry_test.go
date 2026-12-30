package apicontract_test

import (
	"github.com/brazilian-utils/go/areacode"
	"github.com/brazilian-utils/go/bank"
	"github.com/brazilian-utils/go/bankaccount"
	"github.com/brazilian-utils/go/boleto"
	"github.com/brazilian-utils/go/caepf"
	"github.com/brazilian-utils/go/cbo"
	"github.com/brazilian-utils/go/cei"
	"github.com/brazilian-utils/go/cep"
	"github.com/brazilian-utils/go/certidao"
	"github.com/brazilian-utils/go/cest"
	"github.com/brazilian-utils/go/cfop"
	"github.com/brazilian-utils/go/cid10"
	"github.com/brazilian-utils/go/classtrib"
	"github.com/brazilian-utils/go/cnae"
	"github.com/brazilian-utils/go/cnh"
	"github.com/brazilian-utils/go/cno"
	"github.com/brazilian-utils/go/cnpj"
	"github.com/brazilian-utils/go/cns"
	"github.com/brazilian-utils/go/cpf"
	"github.com/brazilian-utils/go/creditcard"
	"github.com/brazilian-utils/go/csosn"
	"github.com/brazilian-utils/go/cst"
	"github.com/brazilian-utils/go/cstibscbs"
	"github.com/brazilian-utils/go/currency"
	"github.com/brazilian-utils/go/date"
	"github.com/brazilian-utils/go/email"
	"github.com/brazilian-utils/go/gtin"
	"github.com/brazilian-utils/go/iban"
	"github.com/brazilian-utils/go/ie"
	"github.com/brazilian-utils/go/isbn"
	"github.com/brazilian-utils/go/legalnature"
	"github.com/brazilian-utils/go/legalprocess"
	"github.com/brazilian-utils/go/licenseplate"
	"github.com/brazilian-utils/go/municipality"
	"github.com/brazilian-utils/go/nbs"
	"github.com/brazilian-utils/go/ncm"
	"github.com/brazilian-utils/go/nfekey"
	"github.com/brazilian-utils/go/nfsekey"
	"github.com/brazilian-utils/go/passport"
	"github.com/brazilian-utils/go/phone"
	"github.com/brazilian-utils/go/pis"
	"github.com/brazilian-utils/go/pixkey"
	"github.com/brazilian-utils/go/pixpayload"
	"github.com/brazilian-utils/go/registroprofissional"
	"github.com/brazilian-utils/go/renavam"
	"github.com/brazilian-utils/go/serviceitem"
	"github.com/brazilian-utils/go/state"
	"github.com/brazilian-utils/go/suframa"
	"github.com/brazilian-utils/go/text"
	"github.com/brazilian-utils/go/vin"
	"github.com/brazilian-utils/go/voterid"
)

// registry maps contract function ids to the functions of this library.
var registry = map[string]any{
	"areaCode.getByMunicipalityCode": areacode.GetByMunicipalityCode,
	"areaCode.getInfo":               areacode.GetInfo,
	"areaCode.listByState":           areacode.ListByState,

	"bank.getByCode": bank.GetByCode,
	"bank.getByIspb": bank.GetByIspb,
	"bank.list":      bank.List,

	"bankAccount.isValid": bankaccount.IsValid,

	"boleto.format":   boleto.Format,
	"boleto.generate": boleto.Generate,
	"boleto.getInfo":  boleto.GetInfo,
	"boleto.isValid":  boleto.IsValid,
	"boleto.parse":    boleto.Parse,

	"caepf.format":  caepf.Format,
	"caepf.isValid": caepf.IsValid,
	"caepf.parse":   caepf.Parse,

	"cbo.format":  cbo.Format,
	"cbo.get":     cbo.Get,
	"cbo.isValid": cbo.IsValid,
	"cbo.parse":   cbo.Parse,

	"cei.format":  cei.Format,
	"cei.isValid": cei.IsValid,
	"cei.parse":   cei.Parse,

	"cep.format":           cep.Format,
	"cep.generate":         cep.Generate,
	"cep.getAddressInfo":   cep.GetAddressInfo,
	"cep.getInfoByAddress": cep.GetCEPFromAddress,
	"cep.getState":         cep.GetState,
	"cep.isValid":          cep.IsValid,
	"cep.parse":            cep.Parse,

	"certidao.format":  certidao.Format,
	"certidao.getInfo": certidao.GetInfo,
	"certidao.isValid": certidao.IsValid,
	"certidao.parse":   certidao.Parse,

	"cest.format":  cest.Format,
	"cest.get":     cest.Get,
	"cest.isValid": cest.IsValid,
	"cest.parse":   cest.Parse,

	"cfop.format":  cfop.Format,
	"cfop.get":     cfop.Get,
	"cfop.isValid": cfop.IsValid,
	"cfop.parse":   cfop.Parse,

	"cid10.format":  cid10.Format,
	"cid10.get":     cid10.Get,
	"cid10.isValid": cid10.IsValid,
	"cid10.parse":   cid10.Parse,

	"classTrib.get":     classtrib.Get,
	"classTrib.isValid": classtrib.IsValid,

	"cnae.format":  cnae.Format,
	"cnae.get":     cnae.Get,
	"cnae.isValid": cnae.IsValid,
	"cnae.parse":   cnae.Parse,

	"cnh.format":   cnh.Format,
	"cnh.generate": cnh.Generate,
	"cnh.isValid":  cnh.IsValid,
	"cnh.parse":    cnh.Parse,

	"cno.format":  cno.Format,
	"cno.isValid": cno.IsValid,
	"cno.parse":   cno.Parse,

	"cnpj.format":   cnpj.Format,
	"cnpj.generate": cnpj.Generate,
	"cnpj.getInfo":  cnpj.GetInfo,
	"cnpj.isValid":  cnpj.IsValid,
	"cnpj.parse":    cnpj.Parse,

	"cns.format":  cns.Format,
	"cns.isValid": cns.IsValid,
	"cns.parse":   cns.Parse,

	"cpf.format":   cpf.Format,
	"cpf.generate": cpf.Generate,
	"cpf.getInfo":  cpf.GetInfo,
	"cpf.isValid":  cpf.IsValid,
	"cpf.parse":    cpf.Parse,

	"creditCard.isValid": creditcard.IsValid,

	"csosn.isValid": csosn.IsValid,

	"cst.isValid": cst.IsValid,

	"cstIbsCbs.get":     cstibscbs.Get,
	"cstIbsCbs.isValid": cstibscbs.IsValid,

	"currency.convertToWords": currency.ConvertRealToText,
	"currency.format":         currency.Format,
	"currency.parse":          currency.Parse,

	"date.addBusinessDays":          date.AddBusinessDays,
	"date.convertToWords":           date.ConvertDateToText,
	"date.differenceInBusinessDays": date.DifferenceInBusinessDays,
	"date.getHolidays":              getHolidays,
	"date.isBusinessDay":            date.IsBusinessDay,
	"date.isHoliday":                date.IsHoliday,
	"date.subBusinessDays":          date.SubBusinessDays,

	"email.isValid": email.IsValid,

	"gtin.getInfo": gtin.GetInfo,
	"gtin.isValid": gtin.IsValid,

	"iban.format":  iban.Format,
	"iban.getInfo": iban.GetInfo,
	"iban.isValid": iban.IsValid,
	"iban.parse":   iban.Parse,

	"ie.isValid": ie.IsValid,

	"isbn.format":  isbn.Format,
	"isbn.getInfo": isbn.GetInfo,
	"isbn.isValid": isbn.IsValid,
	"isbn.parse":   isbn.Parse,

	"legalNature.format":         legalnature.Format,
	"legalNature.generate":       legalnature.Generate,
	"legalNature.get":            legalnature.Get,
	"legalNature.getDescription": orNil(legalnature.GetDescription),
	"legalNature.isValid":        legalnature.IsValid,
	"legalNature.list":           legalnature.List,
	"legalNature.listByCategory": legalnature.ListByCategory,
	"legalNature.parse":          legalnature.Parse,

	"legalProcess.format":   legalprocess.Format,
	"legalProcess.generate": orNil(legalprocess.Generate),
	"legalProcess.getInfo":  legalprocess.GetInfo,
	"legalProcess.isValid":  legalprocess.IsValid,
	"legalProcess.parse":    legalprocess.Parse,

	"licensePlate.convertToMercosul": licenseplate.ConvertToMercosul,
	"licensePlate.format":            licenseplate.Format,
	"licensePlate.generate":          licenseplate.Generate,
	"licensePlate.getFormat":         orNil(licenseplate.GetFormat),
	"licensePlate.isValid":           licenseplate.IsValid,
	"licensePlate.parse":             licenseplate.Parse,

	"municipality.getByCode":      municipality.GetByCode,
	"municipality.getCodeByName":  municipality.GetCodeByName,
	"municipality.list":           municipality.List,
	"municipality.listByAreaCode": municipality.ListByAreaCode,

	"nbs.format":  nbs.Format,
	"nbs.get":     nbs.Get,
	"nbs.isValid": nbs.IsValid,
	"nbs.parse":   nbs.Parse,

	"ncm.format":  ncm.Format,
	"ncm.isValid": ncm.IsValid,
	"ncm.parse":   ncm.Parse,

	"nfeKey.format":  nfekey.Format,
	"nfeKey.getInfo": nfekey.GetInfo,
	"nfeKey.isValid": nfekey.IsValid,
	"nfeKey.parse":   nfekey.Parse,

	"nfseKey.getInfo": nfsekey.GetInfo,
	"nfseKey.isValid": nfsekey.IsValid,
	"nfseKey.parse":   nfsekey.Parse,

	"number.convertToWords": convertToWords,

	"passport.format":   passport.Format,
	"passport.generate": passport.Generate,
	"passport.isValid":  passport.IsValid,
	"passport.parse":    passport.Parse,

	"phone.format":                         phone.Format,
	"phone.generate":                       phone.Generate,
	"phone.isValid":                        phone.IsValid,
	"phone.isValidLandline":                phone.IsValidLandline,
	"phone.isValidMobile":                  phone.IsValidMobile,
	"phone.isValidService":                 phone.IsValidService,
	"phone.parse":                          phone.Parse,
	"phone.removeInternationalDialingCode": phone.RemoveInternationalDialingCode,

	"pis.format":   pis.Format,
	"pis.generate": pis.Generate,
	"pis.isValid":  pis.IsValid,
	"pis.parse":    pis.Parse,

	"pixKey.getInfo": pixkey.GetInfo,
	"pixKey.isValid": pixkey.IsValid,

	"pixPayload.generate": orNil(pixpayload.Generate),
	"pixPayload.getInfo":  pixpayload.GetInfo,
	"pixPayload.isValid":  pixpayload.IsValid,

	"registroProfissional.isValid": registroprofissional.IsValid,

	"renavam.generate": renavam.Generate,
	"renavam.isValid":  renavam.IsValid,

	"serviceItem.get":     serviceitem.Get,
	"serviceItem.isValid": serviceitem.IsValid,

	"state.getByIbgeCode": state.GetByIbgeCode,
	"state.getCapital":    state.GetCapital,
	"state.getCodeByName": state.GetCodeByName,
	"state.getNameByCode": state.GetNameByCode,
	"state.getRegions":    state.GetRegions,
	"state.getTimezone":   state.GetTimezone,
	"state.list":          state.List,
	"state.listByRegion":  state.ListByRegion,

	"suframa.format":   suframa.Format,
	"suframa.generate": suframa.Generate,
	"suframa.isValid":  suframa.IsValid,
	"suframa.parse":    suframa.Parse,

	"text.capitalize":    text.Capitalize,
	"text.removeAccents": text.RemoveAccents,

	"vin.isValid": vin.IsValid,

	"voterId.format":   voterid.Format,
	"voterId.generate": voterid.Generate,
	"voterId.getInfo":  voterid.GetInfo,
	"voterId.isValid":  voterid.IsValid,
	"voterId.parse":    voterid.Parse,
}
