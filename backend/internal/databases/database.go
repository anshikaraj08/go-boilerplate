// logic for connecting database
package database
// databse pooling -> a technique using which a certain number of connections will be opened from our process that is running our backend to our db 

type Database struct{
	Pool *pgxpool.Pool
	log *zerolog.Logger
}
// database connection timeout so if it exceeds it report something is wrong
const DatabasePingTimeout = 10 
