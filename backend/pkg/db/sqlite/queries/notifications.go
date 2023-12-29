package queries

import "01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"

func (dbm *DBModel) AddNotification(note *models.Notification) (int, error) {
	q := `INSERT INTO 'notifications' (userID, fromUserID, type, body, groupID, postID , read, dateCreate) VALUES (?,?,?,?,?,?,?,?)`
	res, err := dbm.DB.Exec(q, note.UserID, note.FromUserID, note.Type, note.Body, note.GroupID, note.PostID, note.Read, note.DateCreate)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (dbm *DBModel) DeleteNotification(id int) error {
	q := `DELETE FROM 'notifications' WHERE id=?`
	res, err := dbm.DB.Exec(q, id)
	if err != nil {
		return err
	}

	return dbm.checkUnique(res)
}
