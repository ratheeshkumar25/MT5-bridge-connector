//+------------------------------------------------------------------+
//| MT5 SOCKET BRIDGE EA (Framed JSON Protocol v2.0)                |
//+------------------------------------------------------------------+
#property strict
#property description "MT5 Socket TCP Bridge EA - Framed JSON Protocol"
#property version     "2.0"

//--- WinSock imports
#import "Ws2_32.dll"
int  WSAStartup(ushort wVersionRequested, uchar &lpWSAData[]);
int  socket(int af,int type,int protocol);
int  bind(int s, uchar &name[], int namelen);
int  listen(int s, int backlog);
int  accept(int s, uchar &addr[], int &addrlen);
int  recv(int s, uchar &buf[], int len, int flags);
int  send(int s, uchar &buf[], int len, int flags);
int  closesocket(int s);
int  WSACleanup();
#import

//--- Configuration
input int PORT = 5001;

//--- Globals
int server_socket = -1;
int client_socket = -1;
uchar recv_buffer[];
int   recv_pos = 0;

//+------------------------------------------------------------------+
int OnInit()
{
   Print("=== Initializing MT5 Socket Bridge EA v2.0 (Framed JSON) ===");
   Print("Port: ", PORT);

   ArrayResize(recv_buffer, 65536);
   ArrayInitialize(recv_buffer, 0);

   uchar wsaData[400];
   if(WSAStartup(0x0202, wsaData) != 0)
   {
      Print("ERROR: WSAStartup failed");
      return(INIT_FAILED);
   }

   server_socket = socket(2, 1, 0); // AF_INET / SOCK_STREAM
   if(server_socket < 0)
   {
      Print("ERROR: Socket creation failed");
      WSACleanup();
      return(INIT_FAILED);
   }

   uchar server_addr[16];
   ArrayInitialize(server_addr, 0);

   server_addr[0] = 2; // AF_INET
   server_addr[2] = uchar(PORT >> 8);
   server_addr[3] = uchar(PORT & 0xFF);

   if(bind(server_socket, server_addr, 16) != 0)
   {
      Print("ERROR: Bind failed on port ", PORT);
      closesocket(server_socket);
      WSACleanup();
      return(INIT_FAILED);
   }

   if(listen(server_socket, 1) != 0)
   {
      Print("ERROR: Listen failed");
      closesocket(server_socket);
      WSACleanup();
      return(INIT_FAILED);
   }

   Print("=== Socket Server READY on PORT ", PORT, " ===");
   Print("Waiting for client connections...");
   Print("Protocol: 4-byte length prefix + JSON payload");

   EventSetTimer(1);
   return(INIT_SUCCEEDED);
}

//+------------------------------------------------------------------+
void ResetClient()
{
   if(client_socket > 0)
   {
      Print("Client disconnected. Resetting socket...");
      closesocket(client_socket);
   }
   client_socket = -1;
   recv_pos = 0;
   ArrayInitialize(recv_buffer, 0);
}

//+------------------------------------------------------------------+
void OnTimer()
{
   // Accept a new client if none connected
   if(client_socket < 0)
   {
      uchar addr[16];
      int alen = 16;
      int new_socket = accept(server_socket, addr, alen);

      if(new_socket > 0)
      {
         client_socket = new_socket;
         recv_pos = 0;
         ArrayInitialize(recv_buffer, 0);
         Print("Client connected from ", addr[4], ".", addr[5], ".", addr[6], ".", addr[7]);
      }
      return;
   }

   // Receive data
   uchar temp_buf[4096];
   int bytes = recv(client_socket, temp_buf, 4096, 0);

   if(bytes < 0)
   {
      // No data available (non-blocking would return -1)
      return;
   }

   if(bytes == 0)
   {
      // Connection closed gracefully
      ResetClient();
      return;
   }

   // Append to buffer
   for(int i = 0; i < bytes; i++)
   {
      recv_buffer[recv_pos++] = temp_buf[i];
   }

   // Process framed messages
   while(true)
   {
      // Need at least 4 bytes for length header
      if(recv_pos < 4)
         break;

      // Read 4-byte big-endian length
      uint frame_len = 0;
      frame_len |= (uint)recv_buffer[0] << 24;
      frame_len |= (uint)recv_buffer[1] << 16;
      frame_len |= (uint)recv_buffer[2] << 8;
      frame_len |= (uint)recv_buffer[3];

      // Sanity check
      if(frame_len == 0 || frame_len > 1048576) // Max 1MB
      {
         Print("ERROR: Invalid frame length: ", frame_len);
         ResetClient();
         return;
      }

      // Check if we have the full frame
      if(recv_pos < (int)(4 + frame_len))
         break; // Wait for more data

      // Extract JSON payload
      uchar json_buf[];
      ArrayResize(json_buf, (int)frame_len + 1);
      ArrayCopy(json_buf, recv_buffer, 0, 4, (int)frame_len);
      json_buf[frame_len] = 0; // Null terminator

      string json_str = CharArrayToString(json_buf, 0, (int)frame_len);

      Print("Received JSON (", frame_len, " bytes): ", json_str);

      // Process the JSON message
      string response_json = ProcessJSON(json_str);

      // Send framed response
      SendFramedJSON(response_json);

      // Remove processed frame from buffer
      int remaining = recv_pos - (4 + (int)frame_len);
      if(remaining > 0)
      {
         uchar temp[];
         ArrayResize(temp, remaining);
         ArrayCopy(temp, recv_buffer, 0, 4 + (int)frame_len, remaining);
         ArrayCopy(recv_buffer, temp, 0, 0, remaining);
         recv_pos = remaining;
      }
      else
      {
         recv_pos = 0;
         ArrayInitialize(recv_buffer, 0);
      }
   }
}

//+------------------------------------------------------------------+
void SendFramedJSON(string json)
{
   if(client_socket < 0)
      return;

   uchar json_buf[];
   int json_len = StringToCharArray(json, json_buf, 0, WHOLE_ARRAY, CP_UTF8) - 1;

   if(json_len <= 0)
      return;

   // Create frame: 4-byte length + JSON
   uchar frame[];
   ArrayResize(frame, 4 + json_len);

   // Big-endian length prefix
   frame[0] = uchar((json_len >> 24) & 0xFF);
   frame[1] = uchar((json_len >> 16) & 0xFF);
   frame[2] = uchar((json_len >> 8) & 0xFF);
   frame[3] = uchar(json_len & 0xFF);

   // Copy JSON payload
   ArrayCopy(frame, json_buf, 4, 0, json_len);

   int sent = send(client_socket, frame, 4 + json_len, 0);

   if(sent <= 0)
   {
      Print("ERROR: Send failed");
      ResetClient();
   }
   else
   {
      Print("Sent JSON (", json_len, " bytes): ", json);
   }
}

//+------------------------------------------------------------------+
string ProcessJSON(string json)
{
   // Parse JSON (simple manual parsing for this example)
   // In production, use a proper JSON parser library

   string req_id = ExtractJSONValue(json, "req_id");
   string msg_type = ExtractJSONValue(json, "type");

   Print("Processing - req_id: ", req_id, ", type: ", msg_type);

   // Handle PING
   if(msg_type == "ping")
   {
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"pong\",\"status\":\"ok\",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Handle ORDER
   if(msg_type == "order")
   {
      // Extract order details from body
      string symbol = ExtractNestedJSONValue(json, "body", "symbol");
      string side = ExtractNestedJSONValue(json, "body", "side");
      string volume_str = ExtractNestedJSONValue(json, "body", "volume");
      double volume = StringToDouble(volume_str);

      if(symbol == "" || volume <= 0)
      {
         return "{\"req_id\":\"" + req_id + "\",\"type\":\"ack\",\"status\":\"error\",\"body\":{\"error\":\"invalid order parameters\"},\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
      }

      // Execute trade
      ENUM_ORDER_TYPE order_type = (side == "BUY" || side == "buy") ? ORDER_TYPE_BUY : ORDER_TYPE_SELL;
      string result = ExecuteOrder(symbol, volume, order_type);

      // Return ACK
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"ack\",\"status\":\"ack\",\"mt5_order_id\":\"" + result + "\",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Handle CLOSE_POSITION
   if(msg_type == "close_position")
   {
      string ticket_str = ExtractNestedJSONValue(json, "body", "ticket");
      long ticket = StringToInteger(ticket_str);

      string result = ClosePosition(ticket);
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"ack\",\"status\":\"" + result + "\",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Handle MODIFY_POSITION
   if(msg_type == "modify_position")
   {
      string ticket_str = ExtractNestedJSONValue(json, "body", "ticket");
      string sl_str = ExtractNestedJSONValue(json, "body", "stop_loss");
      string tp_str = ExtractNestedJSONValue(json, "body", "take_profit");

      long ticket = StringToInteger(ticket_str);
      double sl = StringToDouble(sl_str);
      double tp = StringToDouble(tp_str);

      string result = ModifyPosition(ticket, sl, tp);
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"ack\",\"status\":\"" + result + "\",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Handle GET_POSITIONS
   if(msg_type == "get_positions")
   {
      string positions = GetAllPositions();
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"positions\",\"status\":\"ok\",\"body\":" + positions + ",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Handle GET_ACCOUNT
   if(msg_type == "get_account")
   {
      string account_info = GetAccountInformation();
      return "{\"req_id\":\"" + req_id + "\",\"type\":\"account\",\"status\":\"ok\",\"body\":" + account_info + ",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
   }

   // Unknown message type
   return "{\"req_id\":\"" + req_id + "\",\"type\":\"error\",\"status\":\"unknown_type\",\"ts\":\"" + TimeToString(TimeCurrent(), TIME_DATE|TIME_SECONDS) + "\"}";
}

//+------------------------------------------------------------------+
string ExtractJSONValue(string json, string key)
{
   // Simple JSON value extractor (not robust, for demo purposes)
   string search = "\"" + key + "\"";
   int pos = StringFind(json, search);
   if(pos < 0) return "";

   pos = StringFind(json, "\"", pos + StringLen(search));
   if(pos < 0) return "";

   int end = StringFind(json, "\"", pos + 1);
   if(end < 0) return "";

   return StringSubstr(json, pos + 1, end - pos - 1);
}

//+------------------------------------------------------------------+
string ExtractNestedJSONValue(string json, string parent_key, string child_key)
{
   // Find the parent object
   string search = "\"" + parent_key + "\"";
   int pos = StringFind(json, search);
   if(pos < 0) return "";

   // Find the opening brace of the parent object
   int brace_start = StringFind(json, "{", pos);
   if(brace_start < 0) return "";

   // Find the matching closing brace (simple - doesn't handle nested braces perfectly)
   int brace_end = StringFind(json, "}", brace_start);
   if(brace_end < 0) return "";

   string parent_obj = StringSubstr(json, brace_start, brace_end - brace_start + 1);

   return ExtractJSONValue(parent_obj, child_key);
}

//+------------------------------------------------------------------+
string ExecuteOrder(string symbol, double volume, ENUM_ORDER_TYPE type)
{
   MqlTradeRequest req;
   MqlTradeResult  res;

   ZeroMemory(req);
   ZeroMemory(res);

   req.action = TRADE_ACTION_DEAL;
   req.symbol = symbol;
   req.volume = volume;
   req.type   = type;
   req.deviation = 20;
   req.type_filling = ORDER_FILLING_IOC;

   double price = (type == ORDER_TYPE_BUY) ? SymbolInfoDouble(symbol, SYMBOL_ASK) : SymbolInfoDouble(symbol, SYMBOL_BID);
   req.price = price;

   if(!OrderSend(req, res))
   {
      Print("Order failed: ", res.comment);
      return "ERROR_" + res.comment;
   }

   Print("Order executed: ", res.order, " for ", symbol, " ", volume, " lots");
   return IntegerToString(res.order);
}

//+------------------------------------------------------------------+
string ClosePosition(long ticket)
{
   // Select position by ticket
   if(!PositionSelectByTicket(ticket))
   {
      Print("Position not found: ", ticket);
      return "error_not_found";
   }

   string symbol = PositionGetString(POSITION_SYMBOL);
   double volume = PositionGetDouble(POSITION_VOLUME);
   ENUM_POSITION_TYPE pos_type = (ENUM_POSITION_TYPE)PositionGetInteger(POSITION_TYPE);

   MqlTradeRequest req;
   MqlTradeResult  res;

   ZeroMemory(req);
   ZeroMemory(res);

   req.action = TRADE_ACTION_DEAL;
   req.symbol = symbol;
   req.volume = volume;
   req.type = (pos_type == POSITION_TYPE_BUY) ? ORDER_TYPE_SELL : ORDER_TYPE_BUY;
   req.position = ticket;
   req.deviation = 20;
   req.type_filling = ORDER_FILLING_IOC;

   double price = (pos_type == POSITION_TYPE_BUY) ? SymbolInfoDouble(symbol, SYMBOL_BID) : SymbolInfoDouble(symbol, SYMBOL_ASK);
   req.price = price;

   if(!OrderSend(req, res))
   {
      Print("Close position failed: ", res.comment);
      return "error_" + res.comment;
   }

   Print("Position closed: ", ticket);
   return "ok";
}

//+------------------------------------------------------------------+
string ModifyPosition(long ticket, double sl, double tp)
{
   if(!PositionSelectByTicket(ticket))
   {
      Print("Position not found: ", ticket);
      return "error_not_found";
   }

   string symbol = PositionGetString(POSITION_SYMBOL);

   MqlTradeRequest req;
   MqlTradeResult  res;

   ZeroMemory(req);
   ZeroMemory(res);

   req.action = TRADE_ACTION_SLTP;
   req.symbol = symbol;
   req.position = ticket;
   req.sl = sl;
   req.tp = tp;

   if(!OrderSend(req, res))
   {
      Print("Modify position failed: ", res.comment);
      return "error_" + res.comment;
   }

   Print("Position modified: ", ticket, " SL:", sl, " TP:", tp);
   return "ok";
}

//+------------------------------------------------------------------+
string GetAllPositions()
{
   string result = "[";
   int total = PositionsTotal();

   for(int i = 0; i < total; i++)
   {
      ulong ticket = PositionGetTicket(i);
      if(ticket > 0)
      {
         string symbol = PositionGetString(POSITION_SYMBOL);
         ENUM_POSITION_TYPE type = (ENUM_POSITION_TYPE)PositionGetInteger(POSITION_TYPE);
         double volume = PositionGetDouble(POSITION_VOLUME);
         double open_price = PositionGetDouble(POSITION_PRICE_OPEN);
         double current_price = PositionGetDouble(POSITION_PRICE_CURRENT);
         double sl = PositionGetDouble(POSITION_SL);
         double tp = PositionGetDouble(POSITION_TP);
         double profit = PositionGetDouble(POSITION_PROFIT);
         double swap = PositionGetDouble(POSITION_SWAP);
         datetime open_time = (datetime)PositionGetInteger(POSITION_TIME);

         if(i > 0) result += ",";

         result += "{";
         result += "\"ticket\":" + IntegerToString(ticket) + ",";
         result += "\"symbol\":\"" + symbol + "\",";
         result += "\"type\":\"" + ((type == POSITION_TYPE_BUY) ? "BUY" : "SELL") + "\",";
         result += "\"volume\":" + DoubleToString(volume, 2) + ",";
         result += "\"open_price\":" + DoubleToString(open_price, _Digits) + ",";
         result += "\"current_price\":" + DoubleToString(current_price, _Digits) + ",";
         result += "\"stop_loss\":" + DoubleToString(sl, _Digits) + ",";
         result += "\"take_profit\":" + DoubleToString(tp, _Digits) + ",";
         result += "\"profit\":" + DoubleToString(profit, 2) + ",";
         result += "\"swap\":" + DoubleToString(swap, 2) + ",";
         result += "\"open_time\":\"" + TimeToString(open_time, TIME_DATE|TIME_SECONDS) + "\"";
         result += "}";
      }
   }

   result += "]";
   return result;
}

//+------------------------------------------------------------------+
string GetAccountInformation()
{
   double balance = AccountInfoDouble(ACCOUNT_BALANCE);
   double equity = AccountInfoDouble(ACCOUNT_EQUITY);
   double margin = AccountInfoDouble(ACCOUNT_MARGIN);
   double free_margin = AccountInfoDouble(ACCOUNT_MARGIN_FREE);
   double margin_level = AccountInfoDouble(ACCOUNT_MARGIN_LEVEL);
   double profit = AccountInfoDouble(ACCOUNT_PROFIT);
   string currency = AccountInfoString(ACCOUNT_CURRENCY);
   long leverage = AccountInfoInteger(ACCOUNT_LEVERAGE);
   long account_number = AccountInfoInteger(ACCOUNT_LOGIN);
   string account_name = AccountInfoString(ACCOUNT_NAME);
   string server = AccountInfoString(ACCOUNT_SERVER);

   string result = "{";
   result += "\"balance\":" + DoubleToString(balance, 2) + ",";
   result += "\"equity\":" + DoubleToString(equity, 2) + ",";
   result += "\"margin\":" + DoubleToString(margin, 2) + ",";
   result += "\"free_margin\":" + DoubleToString(free_margin, 2) + ",";
   result += "\"margin_level\":" + DoubleToString(margin_level, 2) + ",";
   result += "\"profit\":" + DoubleToString(profit, 2) + ",";
   result += "\"currency\":\"" + currency + "\",";
   result += "\"leverage\":" + IntegerToString(leverage) + ",";
   result += "\"account_number\":\"" + IntegerToString(account_number) + "\",";
   result += "\"account_name\":\"" + account_name + "\",";
   result += "\"server\":\"" + server + "\"";
   result += "}";

   return result;
}

//+------------------------------------------------------------------+
void OnDeinit(const int reason)
{
   Print("Cleaning up...");

   if(client_socket > 0) closesocket(client_socket);
   if(server_socket > 0) closesocket(server_socket);

   WSACleanup();
   EventKillTimer();

   Print("MT5 Socket Bridge Stopped.");
}
//+------------------------------------------------------------------+
