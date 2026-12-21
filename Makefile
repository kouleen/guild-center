thrift=thrift
idl_path = idl/guild-center

gen_service:
	kitex -module github.com/kouleen/guild-center -service guild.service  $(idl_path)/guild.thrift
