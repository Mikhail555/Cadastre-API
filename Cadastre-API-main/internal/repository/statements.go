package repository

const (
	CreateAccount = `INSERT INTO users(login,email,password_hash) VALUES($1,$2,$3)`

	InvalidateSessions = `UPDATE users SET version=version+1 WHERE id=$1 AND version=$2`

	SetAccess = `UPDATE users SET role=$1,blocked=$2,version=version+1 WHERE id=$3`

	CheckReferences = `SELECT t.temporary
  FROM regions r,districts d,settlements s,land_categories c,land_purposes l,ownership_types o,right_types t,owners h

  WHERE r.id=$1
  AND d.id=$2
  AND d.parent_id=r.id
  AND s.id=$3
  AND s.parent_id=d.id
  AND c.id=$4
  AND l.id=$5
  AND l.parent_id=c.id
  AND o.id=$6
  AND t.id=$7
  AND h.id=$8
  AND r.active
  AND d.active
  AND s.active
  AND c.active
  AND l.active
  AND o.active
  AND t.active FOR SHARE`

	InsertPlot = `INSERT INTO land_plots(number,region_id,district_id,settlement_id,address,area,category_id,purpose_id,
    ownership_id,right_id,owner_id,cost,divisible,start_date,end_date,
    geometry,status,created_by,updated_by,registered_at)

  VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,nullif($14,'')::date,nullif($15,'')::date,$16,$17,$18,$18,CASE WHEN $17='registered' THEN now() END)`

	UpdatePlot = `UPDATE land_plots
  SET number=$1,region_id=$2,district_id=$3,settlement_id=$4,address=$5,area=$6,category_id=$7,purpose_id=$8,
    ownership_id=$9,right_id=$10,owner_id=$11,cost=$12,divisible=$13,start_date=nullif($14,'')::date,end_date=nullif($15,'')::date,
    geometry=$16,status=$17,updated_by=$18,updated_at=now(),registered_at=CASE WHEN $17='registered' THEN coalesce(registered_at,now()) END
  WHERE id=$19`

	TransferPlot = `UPDATE land_plots SET owner_id=$1,updated_at=now(),updated_by=$2 WHERE id=$3`

	ArchivePlot = `UPDATE land_plots
  SET previous_status=status,status='archived',archive_kind=$1,archive_reason=$2,archived_at=now(),updated_at=now(),updated_by=$3
  WHERE id=$4`

	RestorePlot = `UPDATE land_plots
  SET status=previous_status,previous_status=NULL,archive_kind=NULL,archive_reason=NULL,archived_at=NULL,updated_at=now(),updated_by=$1
  WHERE id=$2
  AND archive_kind='manual'`

	NewOperation = `INSERT INTO land_plot_operations(kind,user_id) VALUES($1,$2)`

	LinkSource = `INSERT INTO land_plot_operation_sources VALUES($1,$2)`

	InsertResult = `INSERT INTO land_plots(number,region_id,district_id,settlement_id,address,area,category_id,purpose_id,
    ownership_id,right_id,owner_id,cost,divisible,start_date,end_date,
    geometry,status,created_by,updated_by,registered_at)

  SELECT $1,region_id,district_id,settlement_id,address,$2,category_id,purpose_id,
    ownership_id,right_id,owner_id,$3,divisible,start_date,end_date,$4,'registered',$5,$5,now()
  FROM land_plots
  WHERE id=$6`

	LinkResult = `INSERT INTO land_plot_operation_results VALUES($1,$2)`

	ListDictionary = `SELECT * FROM %s ORDER BY id`

	ActiveEntry = `SELECT id FROM %s WHERE active AND id=$1 FOR SHARE`

	RenameEntry = `UPDATE %s SET name=$1,active=$2 WHERE id=$3`

	AddChild = `INSERT INTO %s(name,active,parent_id) VALUES($1,$2,$3)`

	AddRight = `INSERT INTO right_types(name,active,temporary) VALUES($1,$2,$3)`

	AddEntry = `INSERT INTO %s(name,active) VALUES($1,$2)`

	InsertOwner = `INSERT INTO owners(name,type_id) VALUES($1,$2)`

	UpdateOwner = `UPDATE owners SET name=$1,type_id=$2,updated_at=now() WHERE id=$3`

	TouchPlot = `UPDATE land_plots SET updated_by=$1,updated_at=now() WHERE id=$2`

	InsertDocument = `INSERT INTO documents(plot_id,type_id,number,issued,issuer,description)
  VALUES($1,$2,$3,$4::text::date,$5,$6)`

	UpdateDocument = `UPDATE documents
  SET type_id=$2,number=$3,issued=$4::text::date,issuer=$5,description=$6
  WHERE plot_id=$1
  AND id=$7`

	InsertRestriction = `INSERT INTO encumbrances(plot_id,type_id,description,basis,start_date,end_date,created_by)
  VALUES($1,$2,$3,$4,$5::text::date,nullif($6,'')::date,$7)`

	RestrictionPlot = `SELECT plot_id FROM encumbrances WHERE id=$1`

	ReleaseRestriction = `UPDATE encumbrances SET released_at=now(),released_by=$1 WHERE id=$2 AND released_at IS NULL`

	AuditList = `SELECT a.*,u.login FROM audit_logs a JOIN users u ON u.id=a.user_id`
)
