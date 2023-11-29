		

		
		
		
		
		

		
		
		
		
		INSERT INTO users (name,email,password, dateCreate, dateBirth, gender, firstName, lastName) VALUES (?,?,?,?,?,?,?,?);
		INSERT INTO categories (name) VALUES (?), (?), (?), (?);
		
        SELECT auth_user_add('webuser', 'webuser', 0);